// Package model хранит текущие значения метрик агента.
package model

import "sync"

// Agent хранит собранные агентом gauge и counter.
type Agent struct {
	mu       sync.Mutex
	gauges   map[string]float64
	counters map[string]int64
}

// NewAgent создаёт пустое хранилище метрик агента.
func NewAgent() *Agent {
	return &Agent{
		gauges:   make(map[string]float64),
		counters: make(map[string]int64),
	}
}

// SetGauge записывает значение gauge.
func (a *Agent) SetGauge(name string, value float64) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.gauges[name] = value
}

// AddCounter прибавляет delta к значению counter.
func (a *Agent) AddCounter(name string, delta int64) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.counters[name] += delta
}

// SubCounter вычитает delta из значения counter после успешной отправки.
func (a *Agent) SubCounter(name string, delta int64) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.counters[name] -= delta
}

// Gauge возвращает значение gauge и признак, что метрика найдена.
func (a *Agent) Gauge(name string) (float64, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	v, ok := a.gauges[name]
	return v, ok
}

// Counter возвращает значение counter и признак, что метрика найдена.
func (a *Agent) Counter(name string) (int64, bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	v, ok := a.counters[name]
	return v, ok
}

// Snapshot возвращает копии всех gauge и counter.
func (a *Agent) Snapshot() (map[string]float64, map[string]int64) {
	a.mu.Lock()
	defer a.mu.Unlock()

	gauges := make(map[string]float64, len(a.gauges))
	for name, value := range a.gauges {
		gauges[name] = value
	}

	counters := make(map[string]int64, len(a.counters))
	for name, value := range a.counters {
		counters[name] = value
	}

	return gauges, counters
}
