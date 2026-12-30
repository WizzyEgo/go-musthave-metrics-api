package handler

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestPprofHeapEndpoint(t *testing.T) {
	h := NewRouter(nil, newStubStorage())
	req := httptest.NewRequest(http.MethodGet, "/debug/pprof/heap", nil)
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusOK)
	}
	if rec.Body.Len() == 0 {
		t.Fatal("heap profile is empty")
	}
}
