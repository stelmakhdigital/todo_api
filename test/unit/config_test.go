package unit

import (
	"os"
	"testing"

	"github.com/stelmakhdigital/todo_api/configs/environment"
	"github.com/stretchr/testify/assert"
)

func TestNewConfigs_WithEnvVars(t *testing.T) {
	_ = os.Setenv("APP_PORT", "8082")
	_ = os.Setenv("APP_HOST", "0.0.0.0")
	_ = os.Setenv("APP_LOG_LEVEL", "30")
	_ = os.Setenv("API_PREFIX", "api-test")
	_ = os.Setenv("API_VERSION", "v2")
	_ = os.Setenv("APP_UTILS_SKIP_URLS", "test,skip")

	defer func() {
		_ = os.Unsetenv("APP_PORT")
		_ = os.Unsetenv("APP_HOST")
		_ = os.Unsetenv("APP_LOG_LEVEL")
		_ = os.Unsetenv("API_PREFIX")
		_ = os.Unsetenv("API_VERSION")
		_ = os.Unsetenv("APP_UTILS_SKIP_URLS")
	}()

	cfg := environment.NewConfigs()

	assert.Equal(t, 8082, cfg.App.Port)
	assert.Equal(t, "0.0.0.0", cfg.App.Host)
	assert.Equal(t, 30, cfg.App.LogLevel)
	assert.Equal(t, "api-test", cfg.Api.Prefix)
	assert.Equal(t, "v2", cfg.Api.Version)
	assert.Equal(t, "test,skip", cfg.Utils.SkipUrls)
}

func TestNewConfigs_WithDefaults(t *testing.T) {
	// очищаем переменные окружения
	_ = os.Unsetenv("APP_PORT")
	_ = os.Unsetenv("APP_HOST")
	_ = os.Unsetenv("APP_LOG_LEVEL")
	_ = os.Unsetenv("API_PREFIX")
	_ = os.Unsetenv("API_VERSION")
	_ = os.Unsetenv("APP_UTILS_SKIP_URLS")

	cfg := environment.NewConfigs()

	assert.Equal(t, 8081, cfg.App.Port)
	assert.Equal(t, "localhost", cfg.App.Host)
	assert.Equal(t, 20, cfg.App.LogLevel)
	assert.Equal(t, "api", cfg.Api.Prefix)
	assert.Equal(t, "v1", cfg.Api.Version)
	assert.Equal(t, "swagger, liveness-probe, readiness-probe", cfg.Utils.SkipUrls)
}

func TestNewConfigs_InvalidLogLevel(t *testing.T) {
	_ = os.Setenv("APP_LOG_LEVEL", "invalid")
	defer func() { _ = os.Unsetenv("APP_LOG_LEVEL") }()

	cfg := environment.NewConfigs()

	assert.Equal(t, 20, cfg.App.LogLevel)
}

func TestNewConfigs_InvalidPort(t *testing.T) {
	_ = os.Setenv("APP_PORT", "not-a-number")
	defer func() { _ = os.Unsetenv("APP_PORT") }()

	cfg := environment.NewConfigs()

	assert.Equal(t, 8081, cfg.App.Port)
}

func TestNewConfigs_EmptyStringEnv(t *testing.T) {
	_ = os.Setenv("APP_HOST", "")
	defer func() { _ = os.Unsetenv("APP_HOST") }()

	cfg := environment.NewConfigs()

	assert.Equal(t, "localhost", cfg.App.Host)
}
