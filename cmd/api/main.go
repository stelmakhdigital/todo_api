package main

import (
	"github.com/stelmakhdigital/todo_api/internal/app"
)

// @title Todo API
// @version 1.0
// @description API для управления задачами
// @host localhost:8181
// @BasePath /api/v1
// @contact.name Dmitry Stelmakh
// @contact.url https://github.com/stelmakhdigital
// @contact.email stelmakh.digital@yandex.ru

func main() {
	app.Run()
}
