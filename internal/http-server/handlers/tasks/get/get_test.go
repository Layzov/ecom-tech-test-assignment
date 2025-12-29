package get

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"ecom-tech-test-assignment/api"
	"ecom-tech-test-assignment/pkg/response"
)

type mockGetter struct {
	resp *api.TaskDto
	err  error
}

func (m *mockGetter) GetTaskService(key string) (*api.TaskDto, error) {
	return m.resp, m.err
}

func testLogger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func TestGet_Success(t *testing.T) {
	m := &mockGetter{resp: &api.TaskDto{TaskID: "5", Title: "t"}, err: nil}
	req := httptest.NewRequest(http.MethodGet, "/todos/get/5", nil)
	r := httptest.NewRecorder()

	h := New(testLogger(), m)
	h.ServeHTTP(r, req)

	if r.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", r.Code)
	}
	var resp map[string]interface{}
	_ = json.NewDecoder(r.Body).Decode(&resp)
	if resp["task"] == nil {
		t.Fatalf("expected task in response")
	}
}

func TestGet_InvalidPath(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/todos/get", nil)
	r := httptest.NewRecorder()

	h := New(testLogger(), &mockGetter{})
	h.ServeHTTP(r, req)

	if r.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", r.Code)
	}
}

func TestGet_InvalidIDFormat(t *testing.T) {
	req := httptest.NewRequest(http.MethodGet, "/todos/get/abc", nil)
	r := httptest.NewRecorder()

	h := New(testLogger(), &mockGetter{})
	h.ServeHTTP(r, req)

	if r.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", r.Code)
	}
}

func TestGet_NotFound(t *testing.T) {
	m := &mockGetter{resp: nil, err: response.ErrNotFound}
	req := httptest.NewRequest(http.MethodGet, "/todos/get/10", nil)
	r := httptest.NewRecorder()

	h := New(testLogger(), m)
	h.ServeHTTP(r, req)

	if r.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", r.Code)
	}
}

func TestGet_ServiceError(t *testing.T) {
	m := &mockGetter{resp: nil, err: io.ErrUnexpectedEOF}
	req := httptest.NewRequest(http.MethodGet, "/todos/get/8", nil)
	r := httptest.NewRecorder()

	h := New(testLogger(), m)
	h.ServeHTTP(r, req)

	if r.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", r.Code)
	}
}
