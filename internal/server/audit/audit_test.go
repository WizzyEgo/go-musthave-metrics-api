package audit

import (
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

type stubObserver struct {
	mu     sync.Mutex
	events []Event
	err    error
	closed bool
}

func (s *stubObserver) Notify(_ context.Context, event Event) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events = append(s.events, event)
	return s.err
}

func (s *stubObserver) Close() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	return nil
}

func TestPublisherNotifiesAllObservers(t *testing.T) {
	first := &stubObserver{}
	second := &stubObserver{err: io.ErrClosedPipe}
	p := &Publisher{}
	p.Register(first)
	p.Register(second)

	p.Notify(context.Background(), []string{"Alloc", "Frees"}, "192.168.0.42")

	if len(first.events) != 1 {
		t.Fatalf("first observer events = %d, want 1", len(first.events))
	}
	if len(second.events) != 1 {
		t.Fatalf("second observer events = %d, want 1", len(second.events))
	}
	got := first.events[0]
	if got.TS <= 0 {
		t.Fatalf("ts = %d, want unix timestamp", got.TS)
	}
	if strings.Join(got.Metrics, ",") != "Alloc,Frees" {
		t.Fatalf("metrics = %v, want [Alloc Frees]", got.Metrics)
	}
	if got.IPAddress != "192.168.0.42" {
		t.Fatalf("ip_address = %q, want 192.168.0.42", got.IPAddress)
	}
}

func TestPublisherDisabledWhenNoObservers(t *testing.T) {
	p, err := New(nil, "", "")
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	defer p.Close()

	if p.Enabled() {
		t.Fatal("publisher must be disabled without sinks")
	}
	p.Notify(context.Background(), []string{"Alloc"}, "127.0.0.1")
}

func TestFileObserverAppendsJSONLines(t *testing.T) {
	path := filepath.Join(t.TempDir(), "audit.log")
	observer, err := NewFileObserver(path)
	if err != nil {
		t.Fatalf("NewFileObserver() error = %v", err)
	}

	events := []Event{
		{TS: 12345678, Metrics: []string{"Alloc"}, IPAddress: "192.168.0.42"},
		{TS: 12345679, Metrics: []string{"Frees", "PollCount"}, IPAddress: "10.0.0.1"},
	}
	for _, event := range events {
		if err := observer.Notify(context.Background(), event); err != nil {
			t.Fatalf("Notify() error = %v", err)
		}
	}
	if err := observer.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	payload, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	lines := strings.Split(strings.TrimSuffix(string(payload), "\n"), "\n")
	if len(lines) != 2 {
		t.Fatalf("lines = %d, want 2, content = %q", len(lines), payload)
	}

	var got Event
	if err := json.Unmarshal([]byte(lines[0]), &got); err != nil {
		t.Fatalf("unmarshal first line: %v", err)
	}
	if got.TS != 12345678 || got.IPAddress != "192.168.0.42" || strings.Join(got.Metrics, ",") != "Alloc" {
		t.Fatalf("first event = %+v", got)
	}
}

func TestHTTPObserverPostsJSON(t *testing.T) {
	var (
		gotMethod string
		gotType   string
		gotEvent  Event
	)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotMethod = r.Method
		gotType = r.Header.Get("Content-Type")
		if err := json.NewDecoder(r.Body).Decode(&gotEvent); err != nil {
			t.Errorf("decode body: %v", err)
		}
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	observer := NewHTTPObserver(server.URL)
	event := Event{TS: time.Now().Unix(), Metrics: []string{"Alloc"}, IPAddress: "192.168.0.42"}
	if err := observer.Notify(context.Background(), event); err != nil {
		t.Fatalf("Notify() error = %v", err)
	}
	if gotMethod != http.MethodPost {
		t.Fatalf("method = %q, want POST", gotMethod)
	}
	if gotType != "application/json" {
		t.Fatalf("Content-Type = %q, want application/json", gotType)
	}
	if gotEvent.IPAddress != event.IPAddress || strings.Join(gotEvent.Metrics, ",") != "Alloc" {
		t.Fatalf("posted event = %+v", gotEvent)
	}
}

func TestNewOpensFileObserver(t *testing.T) {
	path := filepath.Join(t.TempDir(), "audit.log")
	p, err := New(nil, path, "")
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}
	defer p.Close()

	if !p.Enabled() {
		t.Fatal("publisher must be enabled when audit file is set")
	}

	p.Notify(context.Background(), []string{"Alloc"}, "127.0.0.1")
	if err := p.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}

	payload, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile() error = %v", err)
	}
	if !strings.Contains(string(payload), `"metrics":["Alloc"]`) {
		t.Fatalf("audit file = %s", payload)
	}
}
