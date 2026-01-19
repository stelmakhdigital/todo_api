package middleware

import (
	"context"
	"net/http"
	"time"

	"github.com/stelmakhdigital/todo_api/internal/utils"
)

func WithTimeoutMiddleware(timeout time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Создаем контекст с таймаутом
			ctx, cancel := context.WithTimeout(r.Context(), timeout)
			defer cancel()

			// Канал для отслеживания завершения запроса
			done := make(chan struct{})

			// Запускаем обработчик в горутине
			go func() {
				next.ServeHTTP(w, r.WithContext(ctx))
				close(done)
			}()

			// Ждем завершения или таймаута
			select {
			case <-done:
				// Запрос завершен успешно
				return
			case <-ctx.Done():
				// Таймаут или отмена
				utils.ErrorResponseJSON(w, "Request Timeout", http.StatusRequestTimeout)
				return
			}
		})
	}
}

func CloseClientMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Context().Err() != nil {
			utils.ErrorResponseJSON(w, "Request Cancelled", http.StatusRequestTimeout)
			return
		}
		next.ServeHTTP(w, r)
	})
}
