// Package model описывает JSON-модель метрик, которой обмениваются агент и сервер.
package model

const (
	// Counter — тип накопительной целочисленной метрики.
	Counter = "counter"
	// Gauge — тип метрики с произвольным значением с плавающей точкой.
	Gauge = "gauge"
)

// Metrics — плоская JSON-модель одной метрики.
// Delta и Value объявлены указателями, чтобы отличать 0 от незаданного поля
// и не кодировать пустые значения.
//
// generate:reset
//
//easyjson:json
type Metrics struct {
	ID    string   `json:"id"`              // имя метрики
	MType string   `json:"type"`            // параметр, принимающий значение gauge или counter
	Delta *int64   `json:"delta,omitempty"` // значение метрики в случае передачи counter
	Value *float64 `json:"value,omitempty"` // значение метрики в случае передачи gauge
	Hash  string   `json:"hash,omitempty"`  // подпись значения, если клиент её передаёт
}
