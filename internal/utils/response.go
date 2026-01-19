package utils

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type ErrorResponse struct {
	Message string `json:"message"`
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
	json.NewEncoder(w).Encode(data)
}

func ErrorJSON(w http.ResponseWriter, message interface{}, status int) {
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(ErrorResponse{Message: formatError(message)})
}

func ResponseStatus(w http.ResponseWriter, status int) {
	w.WriteHeader(status)
}

func ResponseError(w http.ResponseWriter, err error, status int) {
	http.Error(w, err.Error(), status)
}
