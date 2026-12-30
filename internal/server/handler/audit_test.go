package handler

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
)

type stubAuditor struct {
	mu     sync.Mutex
	events []auditCall
}

type auditCall struct {
	metrics []string
	ip      string
}

func (s *stubAuditor) Notify(_ context.Context, metrics []string, ipAddress string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.events = append(s.events, auditCall{
		metrics: append([]string(nil), metrics...),
		ip:      ipAddress,
	})
}

func TestAuditAfterSuccessfulUpdates(t *testing.T) {
	store := newStubStorage()
	auditor := &stubAuditor{}
	h := newRouter(nil, store, "", auditor)

	req := httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/update/gauge/Alloc/1.5", nil)
	req.RemoteAddr = "192.168.0.42:3456"
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("plain update status = %d, want %d", rec.Code, http.StatusOK)
	}

	req = httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/update", strings.NewReader(
		`{"id":"PollCount","type":"counter","delta":2}`,
	))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = "10.0.0.8:1111"
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("json update status = %d, want %d", rec.Code, http.StatusOK)
	}

	req = httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/updates/", strings.NewReader(
		`[{"id":"Frees","type":"gauge","value":3},{"id":"PollCount","type":"counter","delta":1}]`,
	))
	req.Header.Set("Content-Type", "application/json")
	req.RemoteAddr = "[::1]:8080"
	rec = httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("batch update status = %d, want %d", rec.Code, http.StatusOK)
	}

	if len(auditor.events) != 3 {
		t.Fatalf("audit events = %d, want 3", len(auditor.events))
	}
	if strings.Join(auditor.events[0].metrics, ",") != "Alloc" || auditor.events[0].ip != "192.168.0.42" {
		t.Fatalf("plain update audit = %+v", auditor.events[0])
	}
	if strings.Join(auditor.events[1].metrics, ",") != "PollCount" || auditor.events[1].ip != "10.0.0.8" {
		t.Fatalf("json update audit = %+v", auditor.events[1])
	}
	if strings.Join(auditor.events[2].metrics, ",") != "Frees,PollCount" || auditor.events[2].ip != "::1" {
		t.Fatalf("batch update audit = %+v", auditor.events[2])
	}
}

func TestAuditSkippedForFailedAndReadRequests(t *testing.T) {
	store := newStubStorage()
	store.UpdateGauge(context.Background(), "Alloc", 1)
	auditor := &stubAuditor{}
	h := newRouter(nil, store, "", auditor)

	requests := []*http.Request{
		httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/update/gauge/Alloc/abc", nil),
		httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/value/gauge/Alloc", nil),
		httptest.NewRequestWithContext(context.Background(), http.MethodPost, "/value", strings.NewReader(`{"id":"Alloc","type":"gauge"}`)),
		httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/", nil),
	}
	requests[2].Header.Set("Content-Type", "application/json")

	for _, req := range requests {
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
	}

	if len(auditor.events) != 0 {
		t.Fatalf("audit events = %+v, want none", auditor.events)
	}
}
