// Package middleware содержит HTTP-middleware сервера метрик.
package middleware

import (
	"net/http"
	"sync"
	"time"

	"go.uber.org/zap"
)

var loggingWriterPool = sync.Pool{
	New: func() any {
		return &loggingResponseWriter{data: &responseData{}}
	},
}

// RequestLogger пишет метод, URI, статус, размер и длительность запроса.
func RequestLogger(log *zap.Logger) func(http.Handler) http.Handler {
	if log == nil {
		log = zap.NewNop()
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			start := time.Now()

			lw := loggingWriterPool.Get().(*loggingResponseWriter)
			lw.ResponseWriter = w
			lw.data.status = 0
			lw.data.size = 0

			next.ServeHTTP(lw, r)

			log.Info("request completed",
				zap.String("uri", r.RequestURI),
				zap.String("method", r.Method),
				zap.Duration("duration", time.Since(start)),
				zap.Int("status", lw.data.status),
				zap.Int("size", lw.data.size),
			)
			lw.ResponseWriter = nil
			loggingWriterPool.Put(lw)
		})
	}
}

type responseData struct {
	status int
	size   int
}

type loggingResponseWriter struct {
	http.ResponseWriter
	data *responseData
}

func (w *loggingResponseWriter) Write(b []byte) (int, error) {
	// net/http сам выставляет 200 при Write без WriteHeader, но вызывает
	// WriteHeader у вложенного ResponseWriter, а не у обёртки.
	if w.data.status == 0 {
		w.data.status = http.StatusOK
	}

	size, err := w.ResponseWriter.Write(b)
	w.data.size += size
	return size, err
}

func (w *loggingResponseWriter) WriteHeader(statusCode int) {
	if w.data.status != 0 {
		return
	}

	w.data.status = statusCode
	w.ResponseWriter.WriteHeader(statusCode)
}
