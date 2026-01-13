package main

import (
	"fmt"
	"net/http"

	"github.com/stelmakhdigital/todo_api/configs/environment"
	"github.com/stelmakhdigital/todo_api/configs/logger/console"
	"github.com/stelmakhdigital/todo_api/internal/handlers"
	"github.com/stelmakhdigital/todo_api/internal/middleware"
)

func main() {
	cfg := environment.NewConfigs()
	console.InitLogger(cfg.App.LogLevel)

	addr := fmt.Sprintf("%v:%v", cfg.App.Host, cfg.App.Port)
	console.Log.Info(fmt.Sprintf("Сервер запущен на: %v", addr))

	mux := handlers.AppHandle()
	handler := middleware.ChainMiddleware(
		mux,
		middleware.LoggingMiddleware,
		middleware.HeaderMiddleware,
	)
	http.ListenAndServe(addr, handler)
}
