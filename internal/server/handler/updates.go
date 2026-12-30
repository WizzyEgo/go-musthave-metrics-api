package handler

import (
	"errors"
	"net/http"

	"github.com/mailru/easyjson"
	"go.uber.org/zap"

	"go-musthave-metrics-tpl/internal/model"
	"go-musthave-metrics-tpl/internal/server/storage"
)

// Updates обрабатывает POST /updates с JSON-массивом метрик.
// Весь пакет применяется целиком: ошибка валидации не меняет хранилище.
func Updates(log *zap.Logger, store storage.Storage, auditor Auditor) http.HandlerFunc {
	if log == nil {
		log = zap.NewNop()
	}
	return func(w http.ResponseWriter, r *http.Request) {
		var metrics model.MetricsList
		if err := easyjson.UnmarshalFromReader(r.Body, &metrics); err != nil || metrics == nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		updated, err := store.UpdateBatch(r.Context(), metrics)
		if err != nil {
			writeBatchError(log, w, err)
			return
		}

		names := make([]string, 0, len(metrics))
		for _, metric := range metrics {
			names = append(names, metric.ID)
		}
		publishAudit(auditor, r, names)
		writeJSON(log, w, model.MetricsList(updated))
	}
}

func writeBatchError(log *zap.Logger, w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, storage.ErrEmptyMetricID):
		w.WriteHeader(http.StatusNotFound)
	case errors.Is(err, storage.ErrInvalidMetric):
		w.WriteHeader(http.StatusBadRequest)
	default:
		writeInternalError(log, w, "failed to update metrics batch", err)
	}
}
