package config

import (
	"os"
	"testing"
	"time"
)

func TestLoad(t *testing.T) {
	// Test with default values
	cfg, err := Load()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	// Check default values
	if cfg.Server.Host != "0.0.0.0" {
		t.Errorf("Expected default host '0.0.0.0', got '%s'", cfg.Server.Host)
	}

	if cfg.Server.Port != "2222" {
		t.Errorf("Expected default port '2222', got '%s'", cfg.Server.Port)
	}

	if cfg.SSH.MaxSessions != 100 {
		t.Errorf("Expected default max sessions 100, got %d", cfg.SSH.MaxSessions)
	}
}

func TestLoadWithEnvironmentVariables(t *testing.T) {
	// Set environment variables
	os.Setenv("SSH_HOST", "127.0.0.1")
	os.Setenv("SSH_PORT", "3333")
	os.Setenv("SSH_MAX_SESSIONS", "50")
	os.Setenv("RATE_LIMIT_RPM", "30")
	os.Setenv("SESSION_TIMEOUT", "15m")

	defer func() {
		// Clean up environment variables
		os.Unsetenv("SSH_HOST")
		os.Unsetenv("SSH_PORT")
		os.Unsetenv("SSH_MAX_SESSIONS")
		os.Unsetenv("RATE_LIMIT_RPM")
		os.Unsetenv("SESSION_TIMEOUT")
	}()

	cfg, err := Load()
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	// Check environment variable values
	if cfg.Server.Host != "127.0.0.1" {
		t.Errorf("Expected host '127.0.0.1', got '%s'", cfg.Server.Host)
	}

	if cfg.Server.Port != "3333" {
		t.Errorf("Expected port '3333', got '%s'", cfg.Server.Port)
	}

	if cfg.SSH.MaxSessions != 50 {
		t.Errorf("Expected max sessions 50, got %d", cfg.SSH.MaxSessions)
	}

	if cfg.Security.RateLimit.RequestsPerMinute != 30 {
		t.Errorf("Expected rate limit 30, got %d", cfg.Security.RateLimit.RequestsPerMinute)
	}

	if cfg.Security.SessionTimeout != 15*time.Minute {
		t.Errorf("Expected session timeout 15m, got %v", cfg.Security.SessionTimeout)
	}
}

func TestLoadWithInvalidValues(t *testing.T) {
	// Test with invalid max sessions
	os.Setenv("SSH_MAX_SESSIONS", "invalid")
	defer os.Unsetenv("SSH_MAX_SESSIONS")

	_, err := Load()
	if err == nil {
		t.Error("Expected error for invalid SSH_MAX_SESSIONS, got nil")
	}
}

func TestGetEnvWithDefault(t *testing.T) {
	// Test with existing environment variable
	os.Setenv("TEST_VAR", "test_value")
	defer os.Unsetenv("TEST_VAR")

	result := getEnvWithDefault("TEST_VAR", "default_value")
	if result != "test_value" {
		t.Errorf("Expected 'test_value', got '%s'", result)
	}

	// Test with non-existing environment variable
	result = getEnvWithDefault("NON_EXISTING_VAR", "default_value")
	if result != "default_value" {
		t.Errorf("Expected 'default_value', got '%s'", result)
	}
}