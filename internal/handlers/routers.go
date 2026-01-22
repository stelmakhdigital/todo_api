package handlers

import (
	"fmt"
	"net/http"

	"github.com/stelmakhdigital/todo_api/configs/environment"
	"github.com/stelmakhdigital/todo_api/docs"
	httpSwagger "github.com/swaggo/http-swagger"
)

func RootPath() string {
	return fmt.Sprintf("/%s",
		environment.AppConfigs.Api.Prefix)
}

func regenSwaggerDocs() {
	docs.SwaggerInfo.Host = fmt.Sprintf("%s:%d", environment.AppConfigs.App.Host, environment.AppConfigs.App.Port)
	docs.SwaggerInfo.BasePath = fmt.Sprintf("%s/%s", RootPath(), environment.AppConfigs.Api.Version)
}

func SetupSwaggerRoute(mux *http.ServeMux) {
	regenSwaggerDocs()
	root := fmt.Sprintf("%s/%s", RootPath(), environment.AppConfigs.Api.Version)
	mux.HandleFunc(root+"/docs/", httpSwagger.WrapHandler)
}

// VersionRoute позволяет версионировать эндпоинты
//
// Например: VersionRoute(mux, "GET", "/api", "/v1", "/liveness-probe", h.LivenessProbe)
func VersionRoute(mux *http.ServeMux, method, rootPath, version, urlPath string, handler http.HandlerFunc) {
	fullPath := fmt.Sprintf("%s %s%s%s", method, rootPath, version, urlPath)
	mux.HandleFunc(fullPath, handler)
}
