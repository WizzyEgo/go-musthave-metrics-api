package audit

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

const defaultHTTPTimeout = 5 * time.Second

// HTTPObserver отправляет события аудита POST-запросом на заданный URL.
type HTTPObserver struct {
	url    string
	client *http.Client
}

// NewHTTPObserver создаёт удалённый приёмник аудита.
func NewHTTPObserver(rawURL string) *HTTPObserver {
	return &HTTPObserver{
		url: rawURL,
		client: &http.Client{
			Timeout: defaultHTTPTimeout,
		},
	}
}

// Notify отправляет событие POST-запросом с JSON-телом.
func (o *HTTPObserver) Notify(ctx context.Context, event Event) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return err
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodPost, o.url, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := o.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	_, _ = io.Copy(io.Discard, resp.Body)

	if resp.StatusCode < http.StatusOK || resp.StatusCode >= http.StatusMultipleChoices {
		return fmt.Errorf("audit server returned %s", resp.Status)
	}
	return nil
}

// Close для HTTP-приёмника ничего не делает.
func (o *HTTPObserver) Close() error {
	return nil
}
