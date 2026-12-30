package model

import (
	"fmt"
	"testing"
)

func BenchmarkAgentSnapshot(b *testing.B) {
	agent := NewAgent()
	for i := 0; i < 64; i++ {
		agent.SetGauge(fmt.Sprintf("gauge-%d", i), float64(i))
		agent.AddCounter(fmt.Sprintf("counter-%d", i), int64(i))
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		agent.Snapshot()
	}
}
