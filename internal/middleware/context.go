package middleware

import (
	"context"
	"net/http"
	"time"
)

func WithTimeoutMiddleware(timeout time.Duration) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// добавляем таймаут к контексту
			ctx, cancel := context.WithTimeout(r.Context(), timeout)
			defer cancel()

			// передаем контекст в handler (БЕЗ горутины!)
			// если запускать в горутине то эта и основная горутина
			// будут пытаться писать в один ResponseWriter - будет гонка
			next.ServeHTTP(w, r.WithContext(ctx))

			// в обработчиках (handlers/tasks) уже есть проверка ctx.Err()
			// и возвращается ошибка если нужно
		})
	}
}
