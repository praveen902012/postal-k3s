package main

import (
	"context"
	"os/signal"
	"syscall"

	emailv1 "github.com/example/managed-email-platform/email-service-controller/api/v1"
	"github.com/example/managed-email-platform/email-service-controller/internal/billing"
	"github.com/example/managed-email-platform/email-service-controller/internal/config"
	emailcontroller "github.com/example/managed-email-platform/email-service-controller/internal/controller"
	"github.com/example/managed-email-platform/email-service-controller/internal/events"
	"github.com/example/managed-email-platform/email-service-controller/internal/helm"
	"github.com/example/managed-email-platform/email-service-controller/internal/logging"
	"github.com/example/managed-email-platform/email-service-controller/internal/providers/postal"
	"go.uber.org/zap"
	"k8s.io/apimachinery/pkg/runtime"
	utilruntime "k8s.io/apimachinery/pkg/util/runtime"
	clientgoscheme "k8s.io/client-go/kubernetes/scheme"
	ctrl "sigs.k8s.io/controller-runtime"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		panic(err)
	}

	logger, err := logging.New(cfg.Log)
	if err != nil {
		panic(err)
	}
	defer func() { _ = logger.Sync() }()

	scheme := runtime.NewScheme()
	utilruntime.Must(clientgoscheme.AddToScheme(scheme))
	utilruntime.Must(emailv1.AddToScheme(scheme))

	manager, err := ctrl.NewManager(ctrl.GetConfigOrDie(), ctrl.Options{
		Scheme:                  scheme,
		LeaderElection:          true,
		LeaderElectionID:        "email-service-controller.managed-email.example.com",
		LeaderElectionNamespace: cfg.Helm.Namespace,
	})
	if err != nil {
		logger.Fatal("controller manager setup failed", zap.Error(err))
	}

	helmClient := helm.NewSDKClientWithRESTConfig(manager.GetConfig(), nil, func(format string, args ...any) {
		logger.Sugar().Debugf(format, args...)
	})
	provider := postal.NewProvider(postal.Config{
		DefaultChartRef: cfg.Postal.ChartRef,
		DefaultVersion:  cfg.Postal.Version,
		BaseDomain:      cfg.Postal.BaseDomain,
		CertIssuer:      cfg.Postal.CertIssuer,
		StorageClass:    cfg.Postal.StorageClass,
	}, helmClient, logger)

	reconciler := &emailcontroller.EmailServiceReconciler{
		Provider: provider,
		Billing:  billing.NoopPublisher{},
		Events:   events.NoopPublisher{},
		Logger:   logger,
	}
	if err := reconciler.SetupWithManager(manager); err != nil {
		logger.Fatal("controller setup failed", zap.Error(err))
	}

	ctx, cancel := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	logger.Info("email service controller manager starting")
	if err := manager.Start(ctx); err != nil {
		logger.Fatal("controller manager failed", zap.Error(err))
	}
}
