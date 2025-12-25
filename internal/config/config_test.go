package config

import (
	"os"
	"testing"
)

func TestLoad(t *testing.T) {
	// Test with default values
	cfg := Load()
	
	if cfg.Port != "8080" {
		t.Errorf("Expected default port 8080, got %s", cfg.Port)
	}
	
	if cfg.JWTSecret == "" {
		t.Error("JWT secret should have a default value")
	}
}

func TestLoadWithEnvVars(t *testing.T) {
	// Set environment variable
	os.Setenv("PORT", "9000")
	defer os.Unsetenv("PORT")
	
	cfg := Load()
	
	if cfg.Port != "9000" {
		t.Errorf("Expected port 9000 from env var, got %s", cfg.Port)
	}
}