package middleware

import (
	"fmt"
	"net/http"
	"time"

	"github.com/stelmakhdigital/todo_api/configs/environment"
	"github.com/stelmakhdigital/todo_api/configs/logger/console"
	"github.com/stelmakhdigital/todo_api/internal/utils"
)

// responseWriter оборачивает http.ResponseWriter для захвата кода статуса
type responseWriter struct {
	http.ResponseWriter
	statusCode  int
	wroteHeader bool
}

func newResponseWriter(w http.ResponseWriter) *responseWriter {
	return &responseWriter{ResponseWriter: w, statusCode: http.StatusOK}
}

func (rw *responseWriter) WriteHeader(code int) {
	if !rw.wroteHeader {
		rw.statusCode = code
		rw.wroteHeader = true
		rw.ResponseWriter.WriteHeader(code)
	}
}

func (rw *responseWriter) Write(b []byte) (int, error) {
	if !rw.wroteHeader {
		rw.WriteHeader(http.StatusOK)
	}
	return rw.ResponseWriter.Write(b)
}

func LoggingMiddleware(cfg *environment.Configs) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {

			if utils.IsSkipURLPath(r.URL.Path, cfg) {
				next.ServeHTTP(w, r)
				return
			}

			start := time.Now()
			wrapped := newResponseWriter(w)

			// Получаем request ID из контекста если есть
			requestID := ""
			if id := r.Context().Value("request_id"); id != nil {
				requestID = fmt.Sprintf("[%v] ", id)
			}

			next.ServeHTTP(wrapped, r)
			duration := time.Since(start)
			console.Log.Info(fmt.Sprintf("%s[%v] [%d %v] [%v] - %v",
				requestID, r.Method, wrapped.statusCode, http.StatusText(wrapped.statusCode), duration, r.URL))
		})
	}
}
