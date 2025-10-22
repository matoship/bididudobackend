package config

import (
	"context"
	"fmt"
	"os"
	"time"
)

type Config struct {
	ProjectID        string
	Port             string
	CredentialsFile  string
	RateLimitPerMin  int
	RateLimitBurst   int
	MetricsNamespace string
	MetricsSubsystem string
}

func Load(ctx context.Context) (*Config, error) {
	_ = ctx
	cfg := &Config{
		ProjectID:        os.Getenv("FIREBASE_PROJECT_ID"),
		Port:             getEnvDefault("PORT", "8080"),
		CredentialsFile:  os.Getenv("GOOGLE_APPLICATION_CREDENTIALS"),
		RateLimitPerMin:  getEnvInt("USER_RATE_PER_MIN", 60),
		RateLimitBurst:   getEnvInt("USER_RATE_BURST", 120),
		MetricsNamespace: getEnvDefault("METRICS_NAMESPACE", "bididudo"),
		MetricsSubsystem: getEnvDefault("METRICS_SUBSYSTEM", "api"),
	}

	if cfg.ProjectID == "" {
		return nil, fmt.Errorf("FIREBASE_PROJECT_ID is required")
	}

	return cfg, nil
}

func getEnvDefault(key, fallback string) string {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	return v
}

func getEnvInt(key string, fallback int) int {
	v := os.Getenv(key)
	if v == "" {
		return fallback
	}
	var parsed int
	_, err := fmt.Sscanf(v, "%d", &parsed)
	if err != nil {
		return fallback
	}
	return parsed
}

func MustLoad(ctx context.Context) *Config {
	cfg, err := Load(ctx)
	if err != nil {
		panic(err)
	}
	return cfg
}

func (c *Config) RequestTimeout() time.Duration {
	return 15 * time.Second
}
