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

// setupBeforeRun - конфигурация приложения до старта сервера
func setupBeforeRun(cfg *environment.Configs, logger *console.Logger) http.Handler {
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
	return richHandlers
}

// gracefulShurdown - позволяет правильно завершить работу приложения
func gracefulShurdown(srv *http.Server, logger *console.Logger) {
	logger.Info("Получен сигнал graceful shutdown...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Error(fmt.Sprintf("Ошибка при остановке: %v", err))
		os.Exit(1)
	}

	logger.Info("Сервер остановлен")
}

// Run - запуск сервера приложения
func Run(ctx context.Context, cfg *environment.Configs, logger *console.Logger) {

	appHandler := setupBeforeRun(cfg, logger)

	hostPath := fmt.Sprintf("%v:%v", cfg.App.Host, cfg.App.Port)
	srv := &http.Server{
		Addr:           hostPath,
		Handler:        appHandler,
		ReadTimeout:    15 * time.Second,
		WriteTimeout:   15 * time.Second,
		IdleTimeout:    60 * time.Second,
		MaxHeaderBytes: 1 << 20, // 1 MB
	}
	go func() {
		logger.Info(fmt.Sprintf("Старт сервера на: %v", hostPath))

		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Error(fmt.Sprintf("Не удалось запустить сервер... %v", err))
			os.Exit(1)
		}
	}()
	<-ctx.Done()

	gracefulShurdown(srv, logger)
}
