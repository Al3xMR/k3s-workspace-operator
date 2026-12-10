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

type PlantillaCursoReconciler struct {
	client.Client
	Scheme *runtime.Scheme
}

func (r *PlantillaCursoReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	logger := log.FromContext(ctx)

	var plantilla plataformav1alpha1.PlantillaCurso
	if err := r.Get(ctx, req.NamespacedName, &plantilla); err != nil {
		if apierrors.IsNotFound(err) {
			logger.Info("PlantillaCurso eliminada",
				"namespace", req.Namespace,
				"name", req.Name,
			)
			return ctrl.Result{}, nil
		}
		logger.Error(err, "error al obtener PlantillaCurso",
			"namespace", req.Namespace,
			"name", req.Name,
		)
		return ctrl.Result{}, err
	}

	if !plantilla.DeletionTimestamp.IsZero() {
		logger.Info("PlantillaCurso marcada para eliminacion",
			"namespace", plantilla.Namespace,
			"name", plantilla.Name,
		)
		return ctrl.Result{}, nil
	}

	logger.Info("PlantillaCurso detectada",
		"namespace", plantilla.Namespace,
		"name", plantilla.Name,
		"materia", plantilla.Spec.CodigoMateria,
		"paralelo", plantilla.Spec.Paralelo,
		"nivel", plantilla.Spec.Nivel,
		"herramientas", plantilla.Spec.Herramientas,
		"faseActual", plantilla.Status.Fase,
	)

	return ctrl.Result{}, nil
}

func (r *PlantillaCursoReconciler) SetupWithManager(mgr ctrl.Manager) error {
	return ctrl.NewControllerManagedBy(mgr).
		For(&plataformav1alpha1.PlantillaCurso{}).
		Complete(r)
}