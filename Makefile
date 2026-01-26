.EXPORT_ALL_VARIABLES:
.PHONY: build up swagger test test-race

PROJECT ?= "todo_api"
PROFILE ?= dev
STAGE ?= dev
TAG_VERSION ?=

default: help

help: Makefile
	@echo "\n Выбор команды для "$(PROJECT)" проекта:"
	@sed -n 's/^##//p' $< | column -t -s ':' |  sed -e 's/^/ /'

# $(if condition,then,else) - без пробелов

## - make build: Сборка проекта
build:
	$(if $(STAGE),BUILD_STAGE=${STAGE},BUILD_STAGE=dev) \
	$(if $(TAG_VERSION),TAG=${TAG_VERSION}) \
	docker compose -p ${PROJECT} --profile ${PROFILE} up --build -d --remove-orphans


## - make hook-commit: Запуск хука из группы pre-commit
run-hook:
	lefthook run pre-commit


## - make lint: Запуск только линтера по всему проекту
lint:
	@echo "Проверка проекта линтером.."
	if ! [ -x "$$(command -v golangci-lint)" ]; then \
		echo "Пакет Golangci-lint не установлен. Установка..."; \
		go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest; \
	fi
	@export PATH="$$PATH:$$(go env GOPATH)/bin" && \
	golangci-lint run ./... ${LINT_ARGS}


## - make test: Запуск тестов
test:
	@echo "Запуск тестов..."
	go test -v ./...


## - make test-race: Запуск тестов с race detector
test-race:
	@echo "Запуск тестов с race detector..."
	go test -race -v ./...


## - make swagger: Генерация Swagger доки
swagger:
	@echo "Генерация Swagger.."
	@if ! [ -x "$$(command -v swag)" ]; then \
		echo "Пакет Swag не установлен. Установка..."; \
		go install github.com/swaggo/swag/cmd/swag@latest; \
	fi
	@export PATH="$$PATH:$$(go env GOPATH)/bin" && \
	swag init --parseDependency --parseInternal -g "./cmd/api/main.go"

# Чтобы swag был доступен не только во внутренней shell оболочке Make
# нужно добавить конфигурацию `export PATH="$PATH:$(go env GOPATH)/bin"` в `zsh\bash\fish`
# и применить изменения `source ~/.zshrc`
