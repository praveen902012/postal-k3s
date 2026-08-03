package api

import (
	"net/http"
	"time"

	"github.com/example/managed-email-platform/email-service-controller/internal/config"
	"github.com/example/managed-email-platform/email-service-controller/internal/monitoring"
	"github.com/example/managed-email-platform/email-service-controller/internal/providers"
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

type Dependencies struct {
	Config   config.Config
	DB       *gorm.DB
	Logger   *zap.Logger
	Provider providers.EmailProvider
}

type Server struct {
	deps     Dependencies
	registry *prometheus.Registry
}

func NewServer(deps Dependencies) *Server {
	registry := prometheus.NewRegistry()
	monitoring.Register(registry)
	return &Server{deps: deps, registry: registry}
}

func (s *Server) Router() http.Handler {
	router := gin.New()
	router.Use(gin.Recovery(), s.requestLogger())

	router.GET("/healthz", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "ok"})
	})
	router.GET("/metrics", gin.WrapH(promhttp.HandlerFor(s.registry, promhttp.HandlerOpts{})))

	group := router.Group("/email-services")
	group.POST("", s.createEmailService)
	group.GET("", s.listEmailServices)
	group.GET("/:id", s.getEmailService)
	group.DELETE("/:id", s.deleteEmailService)
	group.PATCH("/:id", s.patchEmailService)
	group.POST("/:id/deploy", s.deployEmailService)
	group.POST("/:id/upgrade", s.upgradeEmailService)
	group.POST("/:id/scale", s.scaleEmailService)
	group.POST("/:id/backup", s.backupEmailService)
	group.POST("/:id/restore", s.restoreEmailService)
	group.POST("/:id/restart", s.restartEmailService)
	group.POST("/:id/verify-domain", s.verifyDomain)
	group.GET("/:id/status", s.status)
	group.GET("/:id/metrics", s.metrics)
	group.GET("/:id/events", s.events)
	group.GET("/:id/logs", s.logs)
	group.POST("/:id/rotate-credentials", s.rotateCredentials)

	return router
}

func (s *Server) requestLogger() gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		s.deps.Logger.Info("api request",
			zap.String("method", c.Request.Method),
			zap.String("path", c.FullPath()),
			zap.Int("status", c.Writer.Status()),
			zap.Duration("duration", time.Since(start)),
		)
		monitoring.APIRequests.WithLabelValues(c.Request.Method, c.FullPath(), http.StatusText(c.Writer.Status())).Inc()
	}
}

type createEmailServiceRequest struct {
	WorkspaceID string                    `json:"workspaceId" binding:"required"`
	Provider    string                    `json:"provider"`
	Version     string                    `json:"version"`
	Plan        string                    `json:"plan" binding:"required"`
	Domains     []string                  `json:"domains"`
	Resources   providers.ResourceProfile `json:"resources"`
	Storage     providers.StorageProfile  `json:"storage"`
	Ingress     providers.IngressProfile  `json:"ingress"`
}

func (s *Server) createEmailService(c *gin.Context) {
	var req createEmailServiceRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
		return
	}
	if req.Provider == "" {
		req.Provider = "postal"
	}
	id := uuid.NewString()
	c.JSON(http.StatusCreated, gin.H{
		"id":          id,
		"workspaceId": req.WorkspaceID,
		"provider":    req.Provider,
		"plan":        req.Plan,
		"state":       "Requested",
	})
}

func (s *Server) listEmailServices(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": []any{}})
}

func (s *Server) getEmailService(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"id": c.Param("id"), "state": "Requested"})
}

func (s *Server) deleteEmailService(c *gin.Context) {
	result, err := s.deps.Provider.Delete(c.Request.Context(), providers.DeleteSpec{ServiceRef: ref(c)})
	respond(c, result, err)
}

func (s *Server) patchEmailService(c *gin.Context) {
	c.JSON(http.StatusAccepted, gin.H{"id": c.Param("id"), "state": "Updating"})
}

func (s *Server) deployEmailService(c *gin.Context) {
	var req createEmailServiceRequest
	_ = c.ShouldBindJSON(&req)
	if req.Provider == "" {
		req.Provider = "postal"
	}
	result, err := s.deps.Provider.Deploy(c.Request.Context(), providers.DeploymentSpec{
		ServiceRef: ref(c),
		Provider:   req.Provider,
		Version:    req.Version,
		Plan:       req.Plan,
		Domains:    req.Domains,
		Resources:  req.Resources,
		Storage:    req.Storage,
		Ingress:    req.Ingress,
		Values:     map[string]any{},
		Labels:     map[string]string{},
	})
	respond(c, result, err)
}

func (s *Server) upgradeEmailService(c *gin.Context) {
	var req struct {
		TargetVersion string `json:"targetVersion" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
		return
	}
	result, err := s.deps.Provider.Upgrade(c.Request.Context(), providers.UpgradeSpec{ServiceRef: ref(c), TargetVersion: req.TargetVersion})
	respond(c, result, err)
}

func (s *Server) scaleEmailService(c *gin.Context) {
	var req struct {
		Replicas int `json:"replicas" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
		return
	}
	result, err := s.deps.Provider.Scale(c.Request.Context(), providers.ScaleSpec{ServiceRef: ref(c), Replicas: req.Replicas})
	respond(c, result, err)
}

func (s *Server) backupEmailService(c *gin.Context) {
	result, err := s.deps.Provider.Backup(c.Request.Context(), providers.BackupSpec{ServiceRef: ref(c), Reason: "api_request"})
	respond(c, result, err)
}

func (s *Server) restoreEmailService(c *gin.Context) {
	var req struct {
		BackupID string `json:"backupId" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
		return
	}
	result, err := s.deps.Provider.Restore(c.Request.Context(), providers.RestoreSpec{ServiceRef: ref(c), BackupID: req.BackupID})
	respond(c, result, err)
}

func (s *Server) restartEmailService(c *gin.Context) {
	c.JSON(http.StatusAccepted, gin.H{"id": c.Param("id"), "status": "restart_requested"})
}

func (s *Server) verifyDomain(c *gin.Context) {
	var req struct {
		Domain string `json:"domain" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
		return
	}
	result, err := s.deps.Provider.VerifyDomain(c.Request.Context(), providers.DomainVerificationSpec{ServiceRef: ref(c), Domain: req.Domain})
	respond(c, result, err)
}

func (s *Server) status(c *gin.Context) {
	result, err := s.deps.Provider.Status(c.Request.Context(), ref(c))
	respond(c, result, err)
}

func (s *Server) metrics(c *gin.Context) {
	result, err := s.deps.Provider.CollectMetrics(c.Request.Context(), ref(c))
	respond(c, result, err)
}

func (s *Server) events(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": []string{"ServiceCreated", "DeploymentStarted", "DeploymentCompleted"}})
}

func (s *Server) logs(c *gin.Context) {
	c.JSON(http.StatusOK, gin.H{"items": []any{}})
}

func (s *Server) rotateCredentials(c *gin.Context) {
	var req struct {
		CredentialID string `json:"credentialId" binding:"required"`
	}
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid_request", "message": err.Error()})
		return
	}
	result, err := s.deps.Provider.RotateCredentials(c.Request.Context(), providers.CredentialRotationSpec{ServiceRef: ref(c), CredentialID: req.CredentialID})
	respond(c, result, err)
}

func ref(c *gin.Context) providers.ServiceRef {
	id := c.Param("id")
	workspaceID := c.GetHeader("X-Workspace-ID")
	namespace := c.GetHeader("X-Workspace-Namespace")
	if namespace == "" {
		namespace = "workspace-" + id
	}
	return providers.ServiceRef{
		ID:          id,
		WorkspaceID: workspaceID,
		Namespace:   namespace,
	}
}

func respond(c *gin.Context, result any, err error) {
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "provider_error", "message": err.Error()})
		return
	}
	c.JSON(http.StatusAccepted, result)
}
