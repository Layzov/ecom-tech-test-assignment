package requestid

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestRequestID_HeaderPreserved(t *testing.T) {
	h := RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := GetReqID(r.Context())
		w.Write([]byte(id))
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.Header.Set("X-Request-ID", "abc123")
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if got := w.Header().Get("X-Request-ID"); got != "abc123" {
		t.Fatalf("expected header to be preserved, got %q", got)
	}
	if body := strings.TrimSpace(w.Body.String()); body != "abc123" {
		t.Fatalf("expected handler to see id in context, got %q", body)
	}
}

func TestRequestID_GeneratedWhenMissing(t *testing.T) {
	h := RequestID(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id := GetReqID(r.Context())
		w.Write([]byte(id))
	}))

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	w := httptest.NewRecorder()
	h.ServeHTTP(w, req)
	if got := w.Header().Get("X-Request-ID"); got == "" {
		t.Fatalf("expected generated header, got empty")
	}
	if body := strings.TrimSpace(w.Body.String()); body == "" {
		t.Fatalf("expected handler to see id in context, got empty")
	}
}

func TestGetReqID_Empty(t *testing.T) {
	if GetReqID(context.Background()) != "" {
		t.Fatalf("expected empty for background context")
	}
	// non-string value
	ctx := context.WithValue(context.Background(), ctxKeyRequestID, 123)
	if GetReqID(ctx) != "" {
		t.Fatalf("expected empty for non-string value")
	}
}
