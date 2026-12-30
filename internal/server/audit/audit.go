// Package audit публикует события успешного приёма метрик в файл и/или по HTTP.
package audit

import (
	"context"
	"fmt"
	"strings"
	"time"

	"go.uber.org/zap"
)

// Event — событие аудита успешного приёма метрик.
//
// generate:reset
type Event struct {
	TS        int64    `json:"ts"`         // время события в Unix-секундах
	Metrics   []string `json:"metrics"`    // имена принятых метрик
	IPAddress string   `json:"ip_address"` // IP-адрес клиента
}

// Observer принимает события аудита.
type Observer interface {
	// Notify обрабатывает одно событие аудита.
	Notify(ctx context.Context, event Event) error
	// Close освобождает ресурсы наблюдателя.
	Close() error
}

// Publisher рассылает события всем зарегистрированным наблюдателям.
type Publisher struct {
	log       *zap.Logger
	observers []Observer
}

// New собирает издателя аудита. Пустые filePath и remoteURL отключают соответствующий приёмник.
func New(log *zap.Logger, filePath, remoteURL string) (*Publisher, error) {
	if log == nil {
		log = zap.NewNop()
	}

	p := &Publisher{log: log}

	if path := strings.TrimSpace(filePath); path != "" {
		observer, err := NewFileObserver(path)
		if err != nil {
			return nil, fmt.Errorf("open audit file: %w", err)
		}
		p.Register(observer)
	}

	if rawURL := strings.TrimSpace(remoteURL); rawURL != "" {
		p.Register(NewHTTPObserver(rawURL))
	}

	return p, nil
}

// Register добавляет наблюдателя.
func (p *Publisher) Register(observer Observer) {
	if p == nil || observer == nil {
		return
	}
	if p.log == nil {
		p.log = zap.NewNop()
	}
	p.observers = append(p.observers, observer)
}

// Enabled сообщает, есть ли хотя бы один приёмник аудита.
func (p *Publisher) Enabled() bool {
	return p != nil && len(p.observers) > 0
}

// Notify формирует событие и отправляет его всем наблюдателям.
// Ошибка одного приёмника не останавливает рассылку остальным.
func (p *Publisher) Notify(ctx context.Context, metrics []string, ipAddress string) {
	if !p.Enabled() {
		return
	}
	if ctx == nil {
		ctx = context.Background()
	}

	event := Event{
		TS:        time.Now().Unix(),
		Metrics:   append([]string(nil), metrics...),
		IPAddress: ipAddress,
	}
	if event.Metrics == nil {
		event.Metrics = []string{}
	}

	log := p.log
	if log == nil {
		log = zap.NewNop()
	}
	for _, observer := range p.observers {
		if err := observer.Notify(ctx, event); err != nil {
			log.Error("failed to publish audit event", zap.Error(err))
		}
	}
}

// Close освобождает ресурсы наблюдателей.
func (p *Publisher) Close() error {
	if p == nil {
		return nil
	}

	var firstErr error
	for _, observer := range p.observers {
		if err := observer.Close(); err != nil && firstErr == nil {
			firstErr = err
		}
	}
	return firstErr
}
