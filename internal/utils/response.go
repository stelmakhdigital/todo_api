package utils

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"

	"github.com/stelmakhdigital/todo_api/configs/logger/console"
)

type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
	Code    int    `json:"code"`
}

func formatError(err interface{}) string {
	switch v := err.(type) {
	case error:
		return v.Error()
	case string:
		return v
	default:
		return fmt.Sprintf("%v", v)
	}
}

func determineStatusCode(message interface{}, status int) int {
	errMsg := strings.ToLower(formatError(message))
	if strings.Contains(errMsg, "validation") ||
		strings.Contains(errMsg, "invalid") ||
		strings.Contains(errMsg, "required") {
		return http.StatusUnprocessableEntity
	}
	if strings.Contains(errMsg, "not found") {
		return http.StatusNotFound
	}
	return status
}

// ResponseJSON - формирует структуру для ответа
func ResponseJSON(w http.ResponseWriter, data interface{}, status int) {
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		console.Log.Error(fmt.Errorf("Не удалось преобразовать в JSON: %w", err))
	}
}

// ErrorResponseJSON - формирует структуру для ответа об ошибке.
//
// Примечание:
// При наличии "validation"|"invalid"|"required" в сообщении об ошибке, переопределяет статус на 422(Unprocessable Entity)
// При наличии "not found" в сообщении об ошибке, переопределяет статус на 404(Not Found)
func ErrorResponseJSON(w http.ResponseWriter, message interface{}, status int) {
	newStatus := determineStatusCode(message, status)
	w.WriteHeader(newStatus)
	err := json.NewEncoder(w).Encode(ErrorResponse{Error: http.StatusText(newStatus), Message: formatError(message), Code: newStatus})
	if err != nil {
		console.Log.Error(fmt.Errorf("Не удалось преобразовать в JSON: %w", err))
	}
}

func ResponseStatus(w http.ResponseWriter, status int) {
	w.WriteHeader(status)
}

func ResponseError(err *error, message *string, status *int) (*error, *string, *int) {
	return err, message, status
}
