package unit

import (
	"testing"

	"github.com/stelmakhdigital/todo_api/configs/environment"
	"github.com/stelmakhdigital/todo_api/internal/utils"
	"github.com/stretchr/testify/assert"
)

func TestIsSkipURLPath(t *testing.T) {
	cfg := &environment.Configs{
		Utils: environment.UtilsConf{
			SkipUrls: "swagger, liveness-probe, readiness-probe",
		},
	}

	tests := []struct {
		name     string
		path     string
		expected bool
	}{
		{
			name:     "should skip swagger path",
			path:     "/api/v1/swagger/index.html",
			expected: true,
		},
		{
			name:     "should skip liveness-probe path",
			path:     "/api/v1/liveness-probe",
			expected: true,
		},
		{
			name:     "should skip readiness-probe path",
			path:     "/api/v1/readiness-probe",
			expected: true,
		},
		{
			name:     "should not skip task path",
			path:     "/api/v1/tasks",
			expected: false,
		},
		{
			name:     "should not skip health path",
			path:     "/api/v1/health",
			expected: false,
		},
		{
			name:     "should handle path with spaces",
			path:     "/api/v1/swagger",
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := utils.IsSkipURLPath(tt.path, cfg)
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestIsSkipURLPath_EmptySkipUrls(t *testing.T) {
	cfg := &environment.Configs{
		Utils: environment.UtilsConf{
			SkipUrls: "",
		},
	}

	result := utils.IsSkipURLPath("/api/v1/tasks", cfg)
	assert.False(t, result)
}

func TestIsSkipURLPath_CustomSkipUrls(t *testing.T) {
	cfg := &environment.Configs{
		Utils: environment.UtilsConf{
			SkipUrls: "custom, test, skip",
		},
	}

	assert.True(t, utils.IsSkipURLPath("/api/v1/custom", cfg))
	assert.True(t, utils.IsSkipURLPath("/api/v1/test", cfg))
	assert.True(t, utils.IsSkipURLPath("/api/v1/skip", cfg))
	assert.False(t, utils.IsSkipURLPath("/api/v1/other", cfg))
}
