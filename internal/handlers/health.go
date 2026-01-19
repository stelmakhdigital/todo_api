package handlers

import (
	"net/http"

	"github.com/stelmakhdigital/todo_api/configs/environment"
	"github.com/stelmakhdigital/todo_api/internal/utils"
)

type HealthHandler struct {
}

func NewHealthHandler() *HealthHandler {
	return &HealthHandler{}
}

func (h *HealthHandler) RegisterRoutes(mux *http.ServeMux, rootPath string) {
	utils.VersionRoute(mux, "GET", rootPath, "/"+environment.AppConfigs.Api.Version, "/liveness-probe", h.LivenessProbe)
	utils.VersionRoute(mux, "GET", rootPath, "/"+environment.AppConfigs.Api.Version, "/readiness-probe", h.ReadinessProbe)
}

// @Summary Проверка доступности сервиса
// @Description Проверка доступности сервиса
// @Tags Health
// @Produce json
// @Success 200 {string} string "Ok"
// @Failure 500 {string} string "Internal Server Error"
// @Router /api/v1/liveness-probe [get]
func (h *HealthHandler) LivenessProbe(w http.ResponseWriter, r *http.Request) {
	if r.Context().Err() != nil {
		utils.ErrorResponseJSON(w, "request cancelled", http.StatusRequestTimeout)
		return
	}
	notImplement := map[string]string{
		"PING": "PONG",
	}
	utils.ResponseJSON(w, notImplement, http.StatusOK)
}

// @Summary Проверка доступности баз данных сервиса
// @Description Проверка доступности баз данных сервиса
// @Tags Health
// @Produce json
// @Success 200 {string} string "Ok"
// @Failure 500 {string} string "Internal Server Error"
// @Router /api/v1/readiness-probe [get]
func (h *HealthHandler) ReadinessProbe(w http.ResponseWriter, r *http.Request) {
	if r.Context().Err() != nil {
		utils.ErrorResponseJSON(w, "request cancelled", http.StatusRequestTimeout)
		return
	}
	notImplement := map[string]string{
		"PING": "PONG",
	}
	utils.ResponseJSON(w, notImplement, http.StatusOK)
}
