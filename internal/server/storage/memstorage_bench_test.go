package storage

import (
	"context"
	"fmt"
	"testing"

	"go-musthave-metrics-tpl/internal/model"
)

func BenchmarkMemStorageUpdateGauge(b *testing.B) {
	store := NewMemStorage()
	ctx := context.Background()

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := store.UpdateGauge(ctx, "Alloc", float64(i)); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkMemStorageUpdateCounter(b *testing.B) {
	store := NewMemStorage()
	ctx := context.Background()

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if err := store.UpdateCounter(ctx, "PollCount", 1); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkMemStorageUpdateBatch(b *testing.B) {
	store := NewMemStorage()
	ctx := context.Background()
	metrics := sampleBatch(64)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := store.UpdateBatch(ctx, metrics); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkMemStorageGetAll(b *testing.B) {
	store := NewMemStorage()
	ctx := context.Background()
	if _, err := store.UpdateBatch(ctx, sampleBatch(128)); err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		store.GetAll(ctx)
	}
}

func sampleBatch(n int) []model.Metrics {
	metrics := make([]model.Metrics, 0, n)
	for i := 0; i < n; i++ {
		if i%2 == 0 {
			value := float64(i) + 0.5
			metrics = append(metrics, model.Metrics{
				ID:    fmt.Sprintf("gauge-%d", i),
				MType: model.Gauge,
				Value: &value,
			})
			continue
		}
		delta := int64(i)
		metrics = append(metrics, model.Metrics{
			ID:    fmt.Sprintf("counter-%d", i),
			MType: model.Counter,
			Delta: &delta,
		})
	}
	return metrics
}
