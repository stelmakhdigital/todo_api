package app

import (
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

func Run() {
	environment.NewConfigs()
	console.InitLogger(environment.AppConfigs.App.LogLevel)
	hostPath := fmt.Sprintf("%v:%v", environment.AppConfigs.App.Host, environment.AppConfigs.App.Port)

	// инициализция зависимостей (работа с БД, репо и сервис)
	db := memory.NewDataBase()
	storage := repository.NewStorage(db)
	taskService := service.NewTaskService(storage)

	mux := http.NewServeMux()
	root := handlers.RootPath()
	handlers.SetupSwaggerRoute(mux)

	healtHandler := handlers.NewHealthHandler()
	healtHandler.RegisterRoutes(mux, root)
	taskHandler := handlers.NewTaskHandler(taskService)
	taskHandler.RegisterRoutes(mux, root)

	richHandlers := middleware.ChainMiddleware(
		mux,
		middleware.WithTimeoutMiddleware(30*time.Second),
		middleware.CloseClientMiddleware,
		middleware.LoggingMiddleware,
		middleware.HeaderMiddleware,
	)

	console.Log.Info(fmt.Sprintf("Старт сервера на: %v", hostPath))
	err := http.ListenAndServe(hostPath, richHandlers)
	if err != nil {
		console.Log.Error(fmt.Sprintf("Не удалось запустить сервер... %v", err))
		os.Exit(1)
	}
}
