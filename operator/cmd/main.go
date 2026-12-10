package main

import (
	"os"

	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/log/zap"
	metricsserver "sigs.k8s.io/controller-runtime/pkg/metrics/server"

	plataformav1alpha1 "k3s-workspace-operator/operator/api/v1alpha1"
	"k3s-workspace-operator/operator/internal/controller"
)

var scheme = runtime.NewScheme()

func init() {
	utilruntime.Must(clientgoscheme.AddToScheme(scheme))
	utilruntime.Must(plataformav1alpha1.AddToScheme(scheme))
}

func main() {
	ctrl.SetLogger(zap.New(zap.UseDevMode(true)))
	logger := ctrl.Log.WithName("setup")

	mgr, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{
		Scheme: scheme,
		Metrics: metricsserver.Options{
			BindAddress: ":8090",
		},
	})
	if err != nil {
		logger.Error(err, "error al inicializar manager")
		os.Exit(1)
	}

	labReconciler := &controller.LaboratorioReconciler{
		Client: mgr.GetClient(),
		Scheme: mgr.GetScheme(),
	}
	if err := labReconciler.SetupWithManager(mgr); err != nil {
		logger.Error(err, "error al registrar controlador de Laboratorio")
		os.Exit(1)
	}

	plantillaReconciler := &controller.PlantillaCursoReconciler{
		Client: mgr.GetClient(),
		Scheme: mgr.GetScheme(),
	}
	if err := plantillaReconciler.SetupWithManager(mgr); err != nil {
		logger.Error(err, "error al registrar controlador de PlantillaCurso")
		os.Exit(1)
	}

	logger.Info("iniciando operador")
	if err := mgr.Start(ctrl.SetupSignalHandler()); err != nil {
		logger.Error(err, "error al ejecutar operador")
		os.Exit(1)
	}
}