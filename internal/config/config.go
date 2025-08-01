package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

// Config holds all application configuration
type Config struct {
	Server   ServerConfig
	SSH      SSHConfig
	Security SecurityConfig
	App      AppConfig
}

// ServerConfig holds server-related configuration
type ServerConfig struct {
	Host string
	Port string
}

// SSHConfig holds SSH-specific configuration
type SSHConfig struct {
	HostKeyPath string
	MaxSessions int
}

// SecurityConfig holds security-related configuration
type SecurityConfig struct {
	RateLimit struct {
		RequestsPerMinute int
		BurstSize         int
	}
	SessionTimeout time.Duration
}

// AppConfig holds application-specific configuration
type AppConfig struct {
	Name    string
	Version string
	Debug   bool
}

// Load loads configuration from environment variables with sensible defaults
func Load() (*Config, error) {
	cfg := &Config{}

	// Server configuration
	cfg.Server.Host = getEnvWithDefault("SSH_HOST", "0.0.0.0")
	cfg.Server.Port = getEnvWithDefault("SSH_PORT", "2222")

	// SSH configuration
	cfg.SSH.HostKeyPath = getEnvWithDefault("SSH_HOST_KEY_PATH", "./keys/ssh_host_key")
	maxSessions, err := strconv.Atoi(getEnvWithDefault("SSH_MAX_SESSIONS", "100"))
	if err != nil {
		return nil, fmt.Errorf("invalid SSH_MAX_SESSIONS value: %w", err)
	}
	cfg.SSH.MaxSessions = maxSessions

	// Security configuration
	rateLimit, err := strconv.Atoi(getEnvWithDefault("RATE_LIMIT_RPM", "60"))
	if err != nil {
		return nil, fmt.Errorf("invalid RATE_LIMIT_RPM value: %w", err)
	}
	cfg.Security.RateLimit.RequestsPerMinute = rateLimit

	burstSize, err := strconv.Atoi(getEnvWithDefault("RATE_LIMIT_BURST", "10"))
	if err != nil {
		return nil, fmt.Errorf("invalid RATE_LIMIT_BURST value: %w", err)
	}
	cfg.Security.RateLimit.BurstSize = burstSize

	sessionTimeout, err := time.ParseDuration(getEnvWithDefault("SESSION_TIMEOUT", "30m"))
	if err != nil {
		return nil, fmt.Errorf("invalid SESSION_TIMEOUT value: %w", err)
	}
	cfg.Security.SessionTimeout = sessionTimeout

	// App configuration
	cfg.App.Name = getEnvWithDefault("APP_NAME", "SSH Portfolio")
	cfg.App.Version = getEnvWithDefault("APP_VERSION", "1.0.0")
	cfg.App.Debug = getEnvWithDefault("DEBUG", "false") == "true"

	return cfg, nil
}

// getEnvWithDefault returns the value of an environment variable or a default value
func getEnvWithDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}