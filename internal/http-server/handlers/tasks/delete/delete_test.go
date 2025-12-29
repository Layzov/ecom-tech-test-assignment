package delete

import (
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"ecom-tech-test-assignment/pkg/response"
)

type mockDeleter struct {
	err error
}

func (m *mockDeleter) DeleteTaskService(key string) error { return m.err }

func testLogger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func TestDelete_Success(t *testing.T) {
	req := httptest.NewRequest(http.MethodDelete, "/todos/delete/3", nil)
	r := httptest.NewRecorder()

	h := New(testLogger(), &mockDeleter{err: nil})
	h.ServeHTTP(r, req)

	if r.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", r.Code)
	}
}

func TestDelete_InvalidPath(t *testing.T) {
	req := httptest.NewRequest(http.MethodDelete, "/todos/delete", nil)
	r := httptest.NewRecorder()

	h := New(testLogger(), &mockDeleter{})
	h.ServeHTTP(r, req)

	if r.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", r.Code)
	}
}

func TestDelete_InvalidIDFormat(t *testing.T) {
	req := httptest.NewRequest(http.MethodDelete, "/todos/delete/abc", nil)
	r := httptest.NewRecorder()

	h := New(testLogger(), &mockDeleter{})
	h.ServeHTTP(r, req)

	if r.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", r.Code)
	}
}

func TestDelete_NotFound(t *testing.T) {
	req := httptest.NewRequest(http.MethodDelete, "/todos/delete/4", nil)
	r := httptest.NewRecorder()

	h := New(testLogger(), &mockDeleter{err: response.ErrNotFound})
	h.ServeHTTP(r, req)

	if r.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", r.Code)
	}
}

func TestDelete_ServiceError(t *testing.T) {
	req := httptest.NewRequest(http.MethodDelete, "/todos/delete/4", nil)
	r := httptest.NewRecorder()

	h := New(testLogger(), &mockDeleter{err: io.ErrUnexpectedEOF})
	h.ServeHTTP(r, req)

	if r.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", r.Code)
	}
}
