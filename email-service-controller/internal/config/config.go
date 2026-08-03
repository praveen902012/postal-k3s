package config

import (
	"fmt"
	"time"

	"github.com/spf13/viper"
)

// Config contains runtime configuration for the controller API process.
type Config struct {
	Server   ServerConfig
	Log      LogConfig
	Database DatabaseConfig
	JWT      JWTConfig
	Postal   PostalConfig
	Helm     HelmConfig
}

type ServerConfig struct {
	Address string
}

type LogConfig struct {
	Level       string
	Development bool
}

type DatabaseConfig struct {
	DSN string
}

type JWTConfig struct {
	Issuer   string
	Audience string
}

type PostalConfig struct {
	ChartRef     string
	Version      string
	BaseDomain   string
	CertIssuer   string
	StorageClass string
}

type HelmConfig struct {
	Namespace        string
	OperationTimeout time.Duration
}

// Load reads configuration from environment variables and optional config files.
func Load() (Config, error) {
	v := viper.New()
	v.SetEnvPrefix("EMAIL_CONTROLLER")
	v.AutomaticEnv()

	v.SetDefault("SERVER_ADDRESS", ":8080")
	v.SetDefault("LOG_LEVEL", "info")
	v.SetDefault("LOG_DEVELOPMENT", false)
	v.SetDefault("POSTAL_CHART_REF", "./charts/postal-runtime")
	v.SetDefault("POSTAL_VERSION", "0.1.0")
	v.SetDefault("POSTAL_BASE_DOMAIN", "managed-email.example.com")
	v.SetDefault("POSTAL_CERT_ISSUER", "letsencrypt-prod")
	v.SetDefault("POSTAL_STORAGE_CLASS", "longhorn")
	v.SetDefault("HELM_NAMESPACE", "managed-email-system")
	v.SetDefault("HELM_OPERATION_TIMEOUT", "10m")

	timeout, err := time.ParseDuration(v.GetString("HELM_OPERATION_TIMEOUT"))
	if err != nil {
		return Config{}, fmt.Errorf("invalid EMAIL_CONTROLLER_HELM_OPERATION_TIMEOUT: %w", err)
	}

	cfg := Config{
		Server: ServerConfig{
			Address: v.GetString("SERVER_ADDRESS"),
		},
		Log: LogConfig{
			Level:       v.GetString("LOG_LEVEL"),
			Development: v.GetBool("LOG_DEVELOPMENT"),
		},
		Database: DatabaseConfig{
			DSN: v.GetString("DATABASE_DSN"),
		},
		JWT: JWTConfig{
			Issuer:   v.GetString("JWT_ISSUER"),
			Audience: v.GetString("JWT_AUDIENCE"),
		},
		Postal: PostalConfig{
			ChartRef:     v.GetString("POSTAL_CHART_REF"),
			Version:      v.GetString("POSTAL_VERSION"),
			BaseDomain:   v.GetString("POSTAL_BASE_DOMAIN"),
			CertIssuer:   v.GetString("POSTAL_CERT_ISSUER"),
			StorageClass: v.GetString("POSTAL_STORAGE_CLASS"),
		},
		Helm: HelmConfig{
			Namespace:        v.GetString("HELM_NAMESPACE"),
			OperationTimeout: timeout,
		},
	}

	if cfg.Database.DSN == "" {
		return Config{}, fmt.Errorf("EMAIL_CONTROLLER_DATABASE_DSN is required")
	}

	return cfg, nil
}
