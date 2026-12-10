package controller

import (
	"context"

	apierrors "k8s.io/apimachinery/pkg/api/errors"
	"k8s.io/apimachinery/pkg/runtime"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/log"

	plataformav1alpha1 "k3s-workspace-operator/operator/api/v1alpha1"
)

type LaboratorioReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

func (r *LaboratorioReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	var lab plataformav1alpha1.Laboratorio
	if err := r.Get(ctx, req.NamespacedName, &lab); err != nil {
		if apierrors.IsNotFound(err) {
			logger.Info("Laboratorio eliminado",
				"namespace", req.Namespace,
				"name", req.Name,
			)
			return ctrl.Result{}, nil
		}
		logger.Error(err, "error al obtener Laboratorio",
			"namespace", req.Namespace,
			"name", req.Name,
		)
		return ctrl.Result{}, err
	}

	if !lab.DeletionTimestamp.IsZero() {
		logger.Info("Laboratorio marcado para eliminacion",
			"namespace", lab.Namespace,
			"name", lab.Name,
			"estudiante", lab.Spec.CorreoInstitucional,
		)
		return ctrl.Result{}, nil
	}

	evento := "actualizado"
	if lab.Status.Fase == "" && lab.Generation == 1 {
		evento = "creado"
	}

	logger.Info("Solicitud de Laboratorio recibida",
		"evento", evento,
		"namespace", lab.Namespace,
		"name", lab.Name,
		"estudiante", lab.Spec.CorreoInstitucional,
		"materia", lab.Spec.CodigoMateria,
		"paralelo", lab.Spec.Paralelo,
		"nivel", lab.Spec.Nivel,
		"inactividadMin", lab.Spec.TiempoInactividadMinutos,
		"faseActual", lab.Status.Fase,
	)

	return ctrl.Result{}, nil
}

func (r *LaboratorioReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&plataformav1alpha1.Laboratorio{}).
		Complete(r)
}