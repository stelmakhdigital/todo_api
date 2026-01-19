package utils

import (
	"encoding/json"
	"fmt"
	"net/http"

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

func ResponseJSON(w http.ResponseWriter, data interface{}, status int) {
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		console.Log.Error(fmt.Errorf("Не удалось преобразовать в JSON: %w", err))
	}
}

func ErrorResponseJSON(w http.ResponseWriter, message interface{}, status int) {
	w.WriteHeader(status)
	err := json.NewEncoder(w).Encode(ErrorResponse{Error: http.StatusText(status), Message: formatError(message), Code: status})
	if err != nil {
		console.Log.Error(fmt.Errorf("Не удалось преобразовать в JSON: %w", err))
	}
}

func ResponseStatus(w http.ResponseWriter, status int) {
	w.WriteHeader(status)
}

func ResponseError(w http.ResponseWriter, err error, status int) {
	http.Error(w, err.Error(), status)
}
