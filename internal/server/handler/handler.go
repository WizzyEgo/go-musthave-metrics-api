// Package handler содержит HTTP-обработчики сервера метрик.
package handler

import (
	"context"
	"net"
	"net/http"
	"strings"

	"github.com/go-chi/chi/v5"
	chimw "github.com/go-chi/chi/v5/middleware"
	"go.uber.org/zap"

	"go-musthave-metrics-tpl/internal/server/middleware"
	"go-musthave-metrics-tpl/internal/server/storage"
)

// Auditor принимает событие аудита после успешного сохранения метрик.
type Auditor interface {
	// Notify сообщает имена сохранённых метрик и IP-адрес клиента.
	Notify(ctx context.Context, metrics []string, ipAddress string)
}

// MetricHandler собирает HTTP-маршрутизатор сервера метрик.
// key — секрет HMAC-SHA256; пустая строка отключает проверку и подпись.
func MetricHandler(log *zap.Logger, store storage.Storage, key string) http.Handler {
	return newRouter(log, store, key, nil)
}

// MetricHandlerWithAudit собирает маршрутизатор и после успешного обновления
// метрик передаёт событие auditor. nil-auditor отключает аудит.
func MetricHandlerWithAudit(log *zap.Logger, store storage.Storage, key string, auditor Auditor) http.Handler {
	return newRouter(log, store, key, auditor)
}

// NewRouter собирает маршрутизатор без подписи запросов и без аудита.
func NewRouter(log *zap.Logger, store storage.Storage) http.Handler {
	return newRouter(log, store, "", nil)
}

func newRouter(log *zap.Logger, store storage.Storage, key string, auditor Auditor) http.Handler {
	if log == nil {
		log = zap.NewNop()
	}

	r := chi.NewRouter()
	r.Use(middleware.RequestLogger(log))
	// Gzip снаружи подписи: декомпрессия запроса происходит раньше проверки,
	// а ответ подписывается до сжатия.
	r.Use(middleware.Gzip)
	if key != "" {
		r.Use(middleware.HashSHA256(key))
	}
	r.Get("/ping", Ping(log, store))
	r.Post("/update/{type}/{name}/{value}", Update(log, store, auditor))
	r.Post("/update", UpdateJSON(log, store, auditor))
	r.Post("/update/", UpdateJSON(log, store, auditor))
	r.Post("/updates", Updates(log, store, auditor))
	r.Post("/updates/", Updates(log, store, auditor))
	r.Get("/value/{type}/{name}", Value(store))
	r.Post("/value", ValueJSON(log, store))
	r.Post("/value/", ValueJSON(log, store))
	r.Get("/", Index(store))
	r.Mount("/debug", chimw.Profiler())
	return r
}

func writeInternalError(log *zap.Logger, w http.ResponseWriter, msg string, err error) {
	if log == nil {
		log = zap.NewNop()
	}
	if err != nil {
		log.Error(msg, zap.Error(err))
	} else {
		log.Error(msg)
	}
	w.WriteHeader(http.StatusInternalServerError)
}

func publishAudit(auditor Auditor, r *http.Request, metrics []string) {
	if auditor == nil {
		return
	}
	auditor.Notify(r.Context(), metrics, clientIP(r))
}

func clientIP(r *http.Request) string {
	host, _, err := net.SplitHostPort(strings.TrimSpace(r.RemoteAddr))
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
