package config

import (
	"os"
	"testing"
)

func TestLoad_GivenNoEnvVars_WhenLoad_ThenReturnsDefaults(t *testing.T) {
	os.Unsetenv("PORT")
	os.Unsetenv("MAX_REQUEST_BODY_BYTES")
	defer func() {
		os.Unsetenv("PORT")
		os.Unsetenv("MAX_REQUEST_BODY_BYTES")
	}()

	cfg := Load()

	if cfg.Port != "8080" {
		t.Errorf("Port = %q, want 8080", cfg.Port)
	}
	if cfg.MaxRequestBodyBytes != 1<<20 {
		t.Errorf("MaxRequestBodyBytes = %d, want 1048576", cfg.MaxRequestBodyBytes)
	}
}

func TestLoad_GivenPORTAndMaxBodySet_WhenLoad_ThenReturnsEnvValues(t *testing.T) {
	os.Setenv("PORT", "9090")
	os.Setenv("MAX_REQUEST_BODY_BYTES", "2048")
	defer func() {
		os.Unsetenv("PORT")
		os.Unsetenv("MAX_REQUEST_BODY_BYTES")
	}()

	cfg := Load()

	if cfg.Port != "9090" {
		t.Errorf("Port = %q, want 9090", cfg.Port)
	}
	if cfg.MaxRequestBodyBytes != 2048 {
		t.Errorf("MaxRequestBodyBytes = %d, want 2048", cfg.MaxRequestBodyBytes)
	}
}

func TestLoad_GivenInvalidMaxBodyBytes_WhenLoad_ThenKeepsDefault(t *testing.T) {
	os.Setenv("MAX_REQUEST_BODY_BYTES", "invalid")
	defer os.Unsetenv("MAX_REQUEST_BODY_BYTES")

	cfg := Load()

	if cfg.MaxRequestBodyBytes != 1<<20 {
		t.Errorf("MaxRequestBodyBytes = %d (invalid env), want default 1048576", cfg.MaxRequestBodyBytes)
	}
}
