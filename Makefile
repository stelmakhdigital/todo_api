.EXPORT_ALL_VARIABLES:
.PHONY: build up swagger

PROJECT ?= "todo_api"
TAG_VERSION ?=
PROFILE ?=

default: help

help: Makefile
	@echo "\n Выбор команды для "$(PROJECT)" проекта:"
	@sed -n 's/^##//p' $< | column -t -s ':' |  sed -e 's/^/ /'

## - make build: Сборка проекта
build:
	BUILD_STAGE=${s} $(if $(TAG_VERSION),TAG=${TAG_VERSION}) docker compose -p ${PROJECT} --profile ${PROFILE} up -d --remove-orphans  --build

run_hook:
	lefthook run pre-commit

lint:
	if ! [ -x "$$(command -v golangci-lint)" ]; then \
		go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest; \
	fi
	golangci-lint run ./...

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