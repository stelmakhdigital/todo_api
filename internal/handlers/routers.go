package handlers

import (
	"fmt"
	"net/http"

	"github.com/stelmakhdigital/todo_api/configs/environment"
	"github.com/stelmakhdigital/todo_api/docs"
	httpSwagger "github.com/swaggo/http-swagger"
)

func RootPath(cfg *environment.Configs) string {
	return fmt.Sprintf("/%s", cfg.Api.Prefix)
}

func regenSwaggerDocs(cfg *environment.Configs) {
	docs.SwaggerInfo.Host = fmt.Sprintf("%s:%d", cfg.App.Host, cfg.App.Port)
	docs.SwaggerInfo.BasePath = fmt.Sprintf("%s/%s", RootPath(cfg), cfg.Api.Version)
}

func SetupSwaggerRoute(mux *http.ServeMux, cfg *environment.Configs) {
	regenSwaggerDocs(cfg)
	root := fmt.Sprintf("%s/%s", RootPath(cfg), cfg.Api.Version)
	mux.HandleFunc(root+"/docs/", httpSwagger.WrapHandler)
}

// VersionRoute позволяет версионировать эндпоинты
//
// Например: VersionRoute(mux, "GET", cfg, "v1", "liveness-probe", h.LivenessProbe)
func VersionRoute(mux *http.ServeMux, method string, cfg *environment.Configs, version, urlPath string, handler http.HandlerFunc) {
	fullPath := fmt.Sprintf("%s %s/%s/%s", method, RootPath(cfg), version, urlPath)
	mux.HandleFunc(fullPath, handler)
}
