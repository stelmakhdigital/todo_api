package main

import (
	"context"
	"os"
	"os/signal"
	"syscall"

	"github.com/stelmakhdigital/todo_api/configs/environment"
	"github.com/stelmakhdigital/todo_api/configs/logger/console"
	"github.com/stelmakhdigital/todo_api/internal/app"
)

// @title Todo API
// @version 1.0
// @description API для управления задачами
// @host localhost:8081
// @BasePath /api/v1
// @contact.name Dmitry Stelmakh
// @contact.url https://github.com/stelmakhdigital
// @contact.email stelmakh.digital@yandex.ru

// main - точка входа в приложение
// Реагирует graceful на сигналы
// SIGINT  (Ctrl+C)    → Прерывание (graceful shutdown)
// SIGTERM (kill)      → Завершение (graceful shutdown)
// SIGKILL (kill -9)   → Убить немедленно (НЕ graceful)
// SIGHUP              → Reload конфигурации (НЕ graceful)
func main() {
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGINT, syscall.SIGTERM)
	defer cancel()

	cfg := environment.NewConfigs()
	console.InitLogger(cfg.App.LogLevel)
	logger := console.Log

	app.Run(ctx, cfg, logger)
}
