package main

import (
	"context"
	"errors"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/example/managed-email-platform/email-service-controller/internal/api"
	"github.com/example/managed-email-platform/email-service-controller/internal/config"
	"github.com/example/managed-email-platform/email-service-controller/internal/database"
	"github.com/example/managed-email-platform/email-service-controller/internal/helm"
	"github.com/example/managed-email-platform/email-service-controller/internal/logging"
	"github.com/example/managed-email-platform/email-service-controller/internal/providers/postal"
	"go.uber.org/zap"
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

	db, err := database.Connect(cfg.Database)
	if err != nil {
		logger.Fatal("database connection failed", zap.Error(err))
	}

	kubeConfig, kubeConfigErr := ctrl.GetConfig()
	if kubeConfigErr != nil {
		logger.Warn("kubernetes config unavailable; helm operations will use local kubeconfig defaults", zap.Error(kubeConfigErr))
	}
	helmClient := helm.NewSDKClientWithRESTConfig(kubeConfig, nil, func(format string, args ...any) {
		logger.Sugar().Debugf(format, args...)
	})
	provider := postal.NewProvider(postal.Config{
		DefaultChartRef: cfg.Postal.ChartRef,
		DefaultVersion:  cfg.Postal.Version,
		BaseDomain:      cfg.Postal.BaseDomain,
		CertIssuer:      cfg.Postal.CertIssuer,
		StorageClass:    cfg.Postal.StorageClass,
	}, helmClient, logger)

	server := api.NewServer(api.Dependencies{
		Config:   cfg,
		DB:       db,
		Logger:   logger,
		Provider: provider,
	})

	httpServer := &http.Server{
		Addr:              cfg.Server.Address,
		Handler:           server.Router(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		logger.Info("email service controller API starting", zap.String("address", cfg.Server.Address))
		if err := httpServer.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Fatal("api server failed", zap.Error(err))
		}
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	<-stop

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := httpServer.Shutdown(ctx); err != nil {
		logger.Error("api server shutdown failed", zap.Error(err))
	}
}
