package main

import (
	"context"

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

func main() {
	ctx := context.Background()
	cfg := environment.NewConfigs()
	console.InitLogger(cfg.App.LogLevel)
	logger := console.Log

	app.Run(ctx, cfg, logger)
}
