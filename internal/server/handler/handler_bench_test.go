package handler

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/mailru/easyjson"

	"go-musthave-metrics-tpl/internal/compress"
	"go-musthave-metrics-tpl/internal/model"
	"go-musthave-metrics-tpl/internal/server/storage"
)

func BenchmarkUpdateJSON(b *testing.B) {
	h := NewRouter(nil, storage.NewMemStorage())
	body := []byte(`{"id":"Alloc","type":"gauge","value":42.5}`)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/update", bytes.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			b.Fatalf("status = %d", rec.Code)
		}
	}
}

func BenchmarkUpdatesBatch(b *testing.B) {
	h := NewRouter(nil, storage.NewMemStorage())
	payload, err := easyjson.Marshal(model.MetricsList(sampleHandlerBatch(48)))
	if err != nil {
		b.Fatal(err)
	}
	compressed, err := compress.Encode(payload)
	if err != nil {
		b.Fatal(err)
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/updates/", bytes.NewReader(compressed))
		req.Header.Set("Content-Type", "application/json")
		req.Header.Set("Content-Encoding", "gzip")
		req.Header.Set("Accept-Encoding", "gzip")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			b.Fatalf("status = %d", rec.Code)
		}
	}
}

func BenchmarkIndex(b *testing.B) {
	store := storage.NewMemStorage()
	if _, err := store.UpdateBatch(context.Background(), sampleHandlerBatch(80)); err != nil {
		b.Fatal(err)
	}
	h := NewRouter(nil, store)

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil)
		req.Header.Set("Accept-Encoding", "gzip")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusOK {
			b.Fatalf("status = %d", rec.Code)
		}
	}
}

func sampleHandlerBatch(n int) []model.Metrics {
	metrics := make([]model.Metrics, 0, n)
	for i := 0; i < n; i++ {
		if i%2 == 0 {
			value := float64(i) + 0.25
			metrics = append(metrics, model.Metrics{
				ID:    fmt.Sprintf("gauge-%d", i),
				MType: model.Gauge,
				Value: &value,
			})
			continue
		}
		delta := int64(1)
		metrics = append(metrics, model.Metrics{
			ID:    fmt.Sprintf("counter-%d", i),
			MType: model.Counter,
			Delta: &delta,
		})
	}
	return metrics
}
