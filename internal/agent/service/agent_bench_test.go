package service

import (
	"testing"

	"go.uber.org/zap"

	"go-musthave-metrics-tpl/internal/agent/config"
)

func BenchmarkCollect(b *testing.B) {
	s := New(config.DefaultAgent(), zap.NewNop())

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.Collect()
	}
}
