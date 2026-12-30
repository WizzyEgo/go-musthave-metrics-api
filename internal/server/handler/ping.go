package handler

import (
	"context"
	"net/http"
	"time"

	"go.uber.org/zap"
)

// Pinger проверяет доступность хранилища.
type Pinger interface {
	Ping(ctx context.Context) error
}

// Ping обрабатывает GET /ping. Успешная проверка хранилища даёт 200,
// ошибка или отсутствие pinger — 500.
func Ping(log *zap.Logger, pinger Pinger) http.HandlerFunc {
	if log == nil {
		log = zap.NewNop()
	}
	return func(w http.ResponseWriter, r *http.Request) {
		if pinger == nil {
			writeInternalError(log, w, "storage ping failed", nil)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), time.Second)
		defer cancel()

		if err := pinger.Ping(ctx); err != nil {
			writeInternalError(log, w, "storage ping failed", err)
			return
		}

		w.WriteHeader(http.StatusOK)
	}
}
