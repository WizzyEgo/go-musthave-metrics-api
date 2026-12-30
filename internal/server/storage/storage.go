// Package storage хранит метрики в памяти, в файле или в PostgreSQL.
package storage

import (
	"context"

	"go-musthave-metrics-tpl/internal/model"
)

// Storage — хранилище метрик сервера.
type Storage interface {
	// UpdateGauge записывает значение gauge, заменяя предыдущее.
	UpdateGauge(ctx context.Context, name string, value float64) error
	// UpdateCounter прибавляет delta к текущему значению counter.
	UpdateCounter(ctx context.Context, name string, value int64) error
	// UpdateBatch применяет набор метрик целиком и возвращает сохранённые значения.
	UpdateBatch(ctx context.Context, metrics []model.Metrics) ([]model.Metrics, error)
	// GetGauge возвращает значение gauge и признак, что метрика найдена.
	GetGauge(ctx context.Context, name string) (float64, bool)
	// GetCounter возвращает значение counter и признак, что метрика найдена.
	GetCounter(ctx context.Context, name string) (int64, bool)
	// GetAll возвращает копии всех gauge и counter.
	GetAll(ctx context.Context) (gauges map[string]float64, counters map[string]int64)
	// Ping проверяет доступность хранилища.
	Ping(ctx context.Context) error
}
