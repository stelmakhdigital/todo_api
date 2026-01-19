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
