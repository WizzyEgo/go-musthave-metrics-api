package audit

import (
	"context"
	"encoding/json"
	"os"
	"sync"
)

// FileObserver дописывает события аудита в конец файла, каждое с новой строки.
type FileObserver struct {
	mu   sync.Mutex
	file *os.File
}

// NewFileObserver открывает файл аудита на дозапись и создаёт его при необходимости.
func NewFileObserver(path string) (*FileObserver, error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
	if err != nil {
		return nil, err
	}
	return &FileObserver{file: file}, nil
}

// Notify записывает событие в файл одной JSON-строкой.
func (o *FileObserver) Notify(_ context.Context, event Event) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}
	payload = append(payload, '\n')

	o.mu.Lock()
	defer o.mu.Unlock()

	if _, err := o.file.Write(payload); err != nil {
		return err
	}
	return o.file.Sync()
}

// Close закрывает файл аудита.
func (o *FileObserver) Close() error {
	if o == nil || o.file == nil {
		return nil
	}
	o.mu.Lock()
	defer o.mu.Unlock()
	err := o.file.Close()
	o.file = nil
	return err
}
