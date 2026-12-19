package controller

import (
	"context"
	"fmt"
	"os"
	"strings"

	corev1 "k8s.io/api/core/v1"
	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/api/resource"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"k8s.io/apimachinery/pkg/util/intstr"
	"k8s.io/client-go/util/retry"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"

	plataformav1alpha1 "k3s-workspace-operator/operator/api/v1alpha1"
)

const (
	defaultPVName  = "nfs-workspaces-pv"
	defaultPVCName = "nfs-workspaces-pvc"
)

type LaboratorioReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

// +kubebuilder:rbac:groups=plataforma.universidad.edu,resources=laboratorios,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups=plataforma.universidad.edu,resources=laboratorios/status,verbs=get;update;patch
// +kubebuilder:rbac:groups="",resources=namespaces,verbs=get;list;watch;create
// +kubebuilder:rbac:groups="",resources=pods,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=services,verbs=get;list;watch;create;update;patch;delete
// +kubebuilder:rbac:groups="",resources=persistentvolumeclaims,verbs=get;list;watch;create

func (r *LaboratorioReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	var lab plataformav1alpha1.Laboratorio
	if err := r.Get(ctx, req.NamespacedName, &lab); err != nil {
		if apierrors.IsNotFound(err) {
			return ctrl.Result{}, nil
		}
		return ctrl.Result{}, err
	}

	if err := r.ensureNamespace(ctx, lab.Namespace); err != nil {
		return ctrl.Result{}, err
	}

	image, port, err := resolveLevelSpec(lab.Spec.Nivel)
	if err != nil {
		logger.Error(err, "nivel de laboratorio no soportado", "nivel", lab.Spec.Nivel)
		_ = r.updateStatus(ctx, req.NamespacedName, "Failed", "")
		return ctrl.Result{}, err
	}

	pvcName := resolvePVCName()
	useEmptyDir := strings.EqualFold(os.Getenv("USE_EMPTYDIR_FALLBACK"), "true")
	if !useEmptyDir {
		if err := r.ensurePVC(ctx, &lab, pvcName); err != nil {
			return ctrl.Result{}, err
		}
	}

	if err := r.ensureService(ctx, &lab, port); err != nil {
		return ctrl.Result{}, err
	}

	urlAcceso := fmt.Sprintf("http://%s.%s.svc.cluster.local:%d", lab.Name, lab.Namespace, port)

	podKey := types.NamespacedName{
		Namespace: lab.Namespace,
		Name:      lab.Name,
	}

	var existingPod corev1.Pod
	err = r.Get(ctx, podKey, &existingPod)
	if apierrors.IsNotFound(err) {
		pod, buildErr := r.buildPod(&lab, image, port, pvcName, useEmptyDir)
		if buildErr != nil {
			return ctrl.Result{}, buildErr
		}
		if createErr := r.Create(ctx, pod); createErr != nil {
			if !apierrors.IsAlreadyExists(createErr) {
				return ctrl.Result{}, createErr
			}
		} else {
			logger.Info("Pod creado para laboratorio",
				"namespace", pod.Namespace,
				"name", pod.Name,
				"image", image,
				"port", port,
			)
		}

		if phaseErr := r.updateStatus(ctx, req.NamespacedName, "Provisioning", urlAcceso); phaseErr != nil {
			return ctrl.Result{}, phaseErr
		}
		return ctrl.Result{}, nil
	}
	if err != nil {
		return ctrl.Result{}, err
	}

	if existingPod.DeletionTimestamp != nil {
		if phaseErr := r.updateStatus(ctx, req.NamespacedName, "Terminating", urlAcceso); phaseErr != nil {
			return ctrl.Result{}, phaseErr
		}
		return ctrl.Result{}, nil
	}

	targetPhase := mapPodPhaseToLabPhase(existingPod.Status.Phase)
	if targetPhase != "" && (lab.Status.Fase != targetPhase || lab.Status.URLAcceso != urlAcceso) {
		if phaseErr := r.updateStatus(ctx, req.NamespacedName, targetPhase, urlAcceso); phaseErr != nil {
			return ctrl.Result{}, phaseErr
		}
		logger.Info("estado de laboratorio actualizado",
			"namespace", lab.Namespace,
			"name", lab.Name,
			"fase", targetPhase,
			"urlAcceso", urlAcceso,
		)
	}

	return ctrl.Result{}, nil
}

func (r *LaboratorioReconciler) ensureNamespace(ctx context.Context, nsName string) error {
	if nsName == "" {
		return nil
	}

	var ns corev1.Namespace
	err := r.Get(ctx, types.NamespacedName{Name: nsName}, &ns)
	if err == nil {
		return nil
	}
	if !apierrors.IsNotFound(err) {
		return err
	}

	newNS := &corev1.Namespace{
		ObjectMeta: metav1.ObjectMeta{
			Name: nsName,
		},
	}
	if createErr := r.Create(ctx, newNS); createErr != nil && !apierrors.IsAlreadyExists(createErr) {
		return createErr
	}
	return nil
}

func resolvePVCName() string {
	pvcName := strings.TrimSpace(os.Getenv("NFS_PVC_NAME"))
	if pvcName == "" {
		return defaultPVCName
	}
	return pvcName
}

func (r *LaboratorioReconciler) ensurePVC(ctx context.Context, lab *plataformav1alpha1.Laboratorio, pvcName string) error {
	var pvc corev1.PersistentVolumeClaim
	err := r.Get(ctx, types.NamespacedName{Name: pvcName, Namespace: lab.Namespace}, &pvc)
	if err == nil {
		return nil
	}
	if !apierrors.IsNotFound(err) {
		return err
	}

	emptyStorageClass := ""
	pvName := strings.TrimSpace(os.Getenv("NFS_PV_NAME"))
	if pvName == "" {
		pvName = defaultPVName
	}

	newPVC := &corev1.PersistentVolumeClaim{
		ObjectMeta: metav1.ObjectMeta{
			Name:      pvcName,
			Namespace: lab.Namespace,
		},
		Spec: corev1.PersistentVolumeClaimSpec{
			AccessModes:      []corev1.PersistentVolumeAccessMode{corev1.ReadWriteMany},
			StorageClassName: &emptyStorageClass,
			VolumeName:       pvName,
			Resources: corev1.VolumeResourceRequirements{
				Requests: corev1.ResourceList{
					corev1.ResourceStorage: resource.MustParse("10Gi"),
				},
			},
		},
	}
	if createErr := r.Create(ctx, newPVC); createErr != nil && !apierrors.IsAlreadyExists(createErr) {
		return createErr
	}
	return nil
}

func (r *LaboratorioReconciler) ensureService(ctx context.Context, lab *plataformav1alpha1.Laboratorio, port int32) error {
	var svc corev1.Service
	err := r.Get(ctx, types.NamespacedName{Name: lab.Name, Namespace: lab.Namespace}, &svc)
	if err == nil {
		return nil
	}
	if !apierrors.IsNotFound(err) {
		return err
	}

	newSVC := &corev1.Service{
		ObjectMeta: metav1.ObjectMeta{
			Name:      lab.Name,
			Namespace: lab.Namespace,
			Labels: map[string]string{
				"app.kubernetes.io/name":           "laboratorio",
				"app.kubernetes.io/instance":       lab.Name,
				"laboratorio":                      lab.Name,
				"plataforma.universidad.edu/nivel": fmt.Sprintf("%d", lab.Spec.Nivel),
			},
		},
		Spec: corev1.ServiceSpec{
			Type: corev1.ServiceTypeClusterIP,
			Selector: map[string]string{
				"laboratorio": lab.Name,
			},
			Ports: []corev1.ServicePort{
				{
					Name:       "workspace",
					Port:       port,
					TargetPort: intstr.FromInt(int(port)),
					Protocol:   corev1.ProtocolTCP,
				},
			},
		},
	}
	if err := ctrl.SetControllerReference(lab, newSVC, r.Scheme); err != nil {
		return err
	}
	if createErr := r.Create(ctx, newSVC); createErr != nil && !apierrors.IsAlreadyExists(createErr) {
		return createErr
	}
	return nil
}

func resolveLevelSpec(nivel int) (string, int32, error) {
	switch nivel {
	case 1:
		return "localhost/registro-local/base-nivel1-ttyd:latest", 7681, nil
	case 2:
		return "localhost/registro-local/base-nivel2-codeserver:latest", 8080, nil
	case 3:
		return "localhost/registro-local/base-nivel3-kasmvnc:latest", 6901, nil
	default:
		return "", 0, fmt.Errorf("nivel %d invalido", nivel)
	}
}

func buildSubPath(lab *plataformav1alpha1.Laboratorio) string {
	student := sanitizePathSegment(lab.Spec.CorreoInstitucional)
	course := sanitizePathSegment(lab.Spec.CodigoMateria)
	if student == "" {
		student = sanitizePathSegment(lab.Name)
	}
	if course == "" {
		course = "workspace"
	}
	return fmt.Sprintf("%s/%s", student, course)
}

func sanitizePathSegment(value string) string {
	lower := strings.ToLower(strings.TrimSpace(value))
	var b strings.Builder
	for _, r := range lower {
		if (r >= 'a' && r <= 'z') || (r >= '0' && r <= '9') || r == '_' || r == '-' {
			b.WriteRune(r)
		} else {
			b.WriteRune('_')
		}
	}
	return strings.Trim(b.String(), "_/")
}

func (r *LaboratorioReconciler) buildPod(
	lab *plataformav1alpha1.Laboratorio,
	image string,
	port int32,
	pvcName string,
	useEmptyDir bool,
) (*corev1.Pod, error) {
	volumeSource := corev1.VolumeSource{
		PersistentVolumeClaim: &corev1.PersistentVolumeClaimVolumeSource{
			ClaimName: pvcName,
		},
	}
	volumeMount := corev1.VolumeMount{
		Name:      "workspace-storage",
		MountPath: "/home/estudiante/workspace",
		SubPath:   buildSubPath(lab),
	}

	if useEmptyDir {
		volumeSource = corev1.VolumeSource{
			EmptyDir: &corev1.EmptyDirVolumeSource{},
		}
		volumeMount = corev1.VolumeMount{
			Name:      "workspace-storage",
			MountPath: "/home/estudiante/workspace",
		}
	}

	pod := &corev1.Pod{
		ObjectMeta: metav1.ObjectMeta{
			Name:      lab.Name,
			Namespace: lab.Namespace,
			Labels: map[string]string{
				"app.kubernetes.io/name":           "laboratorio",
				"app.kubernetes.io/instance":       lab.Name,
				"laboratorio":                      lab.Name,
				"plataforma.universidad.edu/nivel": fmt.Sprintf("%d", lab.Spec.Nivel),
			},
		},
		Spec: corev1.PodSpec{
			Containers: []corev1.Container{
				{
					Name:            "workspace",
					Image:           image,
					ImagePullPolicy: corev1.PullNever,
					Ports: []corev1.ContainerPort{
						{
							Name:          "workspace",
							ContainerPort: port,
							Protocol:      corev1.ProtocolTCP,
						},
					},
					VolumeMounts: []corev1.VolumeMount{volumeMount},
				},
			},
			Volumes: []corev1.Volume{
				{
					Name:         "workspace-storage",
					VolumeSource: volumeSource,
				},
			},
		},
	}

	if err := ctrl.SetControllerReference(lab, pod, r.Scheme); err != nil {
		return nil, err
	}

	return pod, nil
}

func mapPodPhaseToLabPhase(phase corev1.PodPhase) string {
	switch phase {
	case corev1.PodPending:
		return "Provisioning"
	case corev1.PodRunning:
		return "Running"
	case corev1.PodFailed:
		return "Failed"
	case corev1.PodSucceeded:
		return "Completed"
	default:
		return ""
	}
}

func (r *LaboratorioReconciler) updateStatus(ctx context.Context, key types.NamespacedName, fase, urlAcceso string) error {
	return retry.RetryOnConflict(retry.DefaultRetry, func() error {
		var latest plataformav1alpha1.Laboratorio
		if err := r.Get(ctx, key, &latest); err != nil {
			return err
		}
		nextURL := latest.Status.URLAcceso
		if urlAcceso != "" {
			nextURL = urlAcceso
		}
		if latest.Status.Fase == fase && latest.Status.URLAcceso == nextURL {
			return nil
		}
		latest.Status.Fase = fase
		latest.Status.URLAcceso = nextURL
		return r.Status().Update(ctx, &latest)
	})
}

func (r *LaboratorioReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&plataformav1alpha1.Laboratorio{}).
		Owns(&corev1.Pod{}).
		Owns(&corev1.Service{}).
		Complete(r)
}