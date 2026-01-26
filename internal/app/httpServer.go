package app

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/stelmakhdigital/todo_api/configs/environment"
	"github.com/stelmakhdigital/todo_api/configs/logger/console"
	"github.com/stelmakhdigital/todo_api/internal/handlers"
	"github.com/stelmakhdigital/todo_api/internal/middleware"
	"github.com/stelmakhdigital/todo_api/internal/repository"
	"github.com/stelmakhdigital/todo_api/internal/repository/memory"
	"github.com/stelmakhdigital/todo_api/internal/service"
)

func Run(ctx context.Context, cfg *environment.Configs, logger *console.Logger) {
	hostPath := fmt.Sprintf("%v:%v", cfg.App.Host, cfg.App.Port)

	// инициализция зависимостей (работа с БД, репо и сервис)
	db := memory.NewDataBase()
	storage := repository.NewStorage(db)
	taskService := service.NewTaskService(storage)

	mux := http.NewServeMux()
	handlers.SetupSwaggerRoute(mux, cfg)

	healtHandler := handlers.NewHealthHandler()
	healtHandler.RegisterRoutes(mux, cfg)
	taskHandler := handlers.NewTaskHandler(taskService, logger)
	taskHandler.RegisterRoutes(mux, cfg)

	richHandlers := middleware.ChainMiddleware(
		mux,
		middleware.WithTimeoutMiddleware(30*time.Second),
		middleware.CloseClientMiddleware,
		middleware.LoggingMiddleware,
		middleware.HeaderMiddleware,
	)

	logger.Info(fmt.Sprintf("Старт сервера на: %v", hostPath))
	err := http.ListenAndServe(hostPath, richHandlers)
	if err != nil {
		logger.Error(fmt.Sprintf("Не удалось запустить сервер... %v", err))
		os.Exit(1)
	}
}
