package integration

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stelmakhdigital/todo_api/internal/handlers"
	"github.com/stretchr/testify/assert"
)

func TestHealthHandlerLivenessProbe(t *testing.T) {
	handler := handlers.NewHealthHandler()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/liveness-probe", nil)
	w := httptest.NewRecorder()

	handler.LivenessProbe(w, req)

	var response map[string]string
	assert.Equal(t, http.StatusOK, w.Code)
	err := json.NewDecoder(w.Body).Decode(&response)
	assert.NoError(t, err)
	assert.Equal(t, "PONG", response["PING"])
}

func TestHealthHandlerLivenessProbe_CancelledContext(t *testing.T) {
	handler := handlers.NewHealthHandler()
	req := httptest.NewRequest(http.MethodGet, "/api/v1/liveness-probe", nil)
	ctx, cancel := context.WithCancel(req.Context())
	cancel() // Отменяем контекст сразу
	req = req.WithContext(ctx)
	w := httptest.NewRecorder()

	handler.LivenessProbe(w, req)

	assert.Equal(t, http.StatusRequestTimeout, w.Code)

	var response map[string]interface{}
	err := json.NewDecoder(w.Body).Decode(&response)
	assert.NoError(t, err)
	assert.Equal(t, "Request Timeout", response["error"])
	assert.Equal(t, "request cancelled", response["message"])
	assert.Equal(t, float64(http.StatusRequestTimeout), response["code"])
}
