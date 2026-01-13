package handlers

import (
	"fmt"
	"net/http"

	"github.com/stelmakhdigital/todo_api/configs/environment"
	"github.com/stelmakhdigital/todo_api/internal/handlers/tasks"
	// "github.com/stelmakhdigital/todo_api/configs/logger/console"
)

func rootPath() string {
	return fmt.Sprintf("/%v/%v", environment.AppConfigs.Api.Prefix, environment.AppConfigs.Api.Version)
}

func AppHandle() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc(fmt.Sprintf("%v/tasks", rootPath()), tasks.GetPostTasksHandler)
	mux.HandleFunc(fmt.Sprintf("%v/tasks/{id}", rootPath()), tasks.GetPutDeleteTasksIDHandler)
	return mux
}
