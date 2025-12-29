package render

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestJSON_SetsContentTypeAndEncodes(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	w := httptest.NewRecorder()

	JSON(w, r, map[string]string{"a": "b"})
	if w.Header().Get("Content-Type") == "" {
		t.Fatalf("expected Content-Type header set")
	}
	if !strings.HasPrefix(w.Body.String(), "{") {
		t.Fatalf("expected json output, got %q", w.Body.String())
	}
}

// writer that returns error
type errWriter struct{}

func (e *errWriter) Header() http.Header       { return http.Header{} }
func (e *errWriter) Write([]byte) (int, error) { return 0, errors.New("boom") }
func (e *errWriter) WriteHeader(int)           {}

func TestJSON_EncodeErrorDoesNotPanic(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	w := &errWriter{}
	JSON(w, r, func() {}) // encoding func triggers write error but must not panic
}

func TestDecodeJSON_NilReader(t *testing.T) {
	if err := DecodeJSON(nil, &struct{}{}); err == nil {
		t.Fatalf("expected error for nil reader")
	}
}

func TestDecodeJSON_InvalidJSON(t *testing.T) {
	if err := DecodeJSON(strings.NewReader("{bad json"), &struct{}{}); err == nil {
		t.Fatalf("expected error for invalid json")
	}
}

func TestDecodeJSON_MultipleObjects(t *testing.T) {
	r := strings.NewReader("{} {}")
	var v struct{}
	if err := DecodeJSON(r, &v); err == nil {
		t.Fatalf("expected error for multiple objects")
	}
}
