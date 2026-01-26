# API To-Do List Application

![API To-Do List Application](./assets/todo-cli-header.png)

![Coverage](https://img.shields.io/endpoint?url=https://gist.githubusercontent.com/username/gist-id/raw/coverage-badge.json)


## Описание

Небольшое REST-Api приложение для управления задачами. 

Позволяет создавать, редактировать, просматривать и удалять задачи, а также отслеживать их статусы и получать статистику.


## Установка

```bash
# Клонировать репозиторий и установить зависимости
go mod download

# Собрать приложение
go build -o todo

# Или запустить напрямую
go run main.go
```

## Тестирование

Запуск всех тестов

```go
go test ./...
```

> добавьте аргумент `-v` если нужен детальный вывод

Для просмотра покрытия тестами пакетов

```go
go test -cover ./...
```

Более детальный отчет в `html`

```go
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## Разработка

При разработке нужно включить git-hooks для автоматизации запуска тестов, проверки кода и других подобных задач

```bash
brew install lefthook
```

Установить необходимые зависимости 

```bash
go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
go install golang.org/x/tools/cmd/goimports@latest
```

Обновить хуки после изменения конфига

```bash
lefthook install -f
```

Проверка конфигурационного файла `lefthook.yml`

```bash
lefthook dump
```

Запуск хуков

```bash
lefthook run pre-commit
lefthook run pre-push
```

Запуск конкретной команды 

```bash
lefthook run pre-commit --commands="lint"
```

Пропустить все хуки

```bash
LEFTHOOK=0 git commit -m "message"
```
