package put

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"ecom-tech-test-assignment/api"
	"ecom-tech-test-assignment/pkg/response"
)

type mockPutter struct {
	resp *api.TaskDto
	err  error
}

func (m *mockPutter) PutTaskService(key string, taskDtoShort api.TaskDtoShort) (*api.TaskDto, error) {
	return m.resp, m.err
}

func testLogger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func TestPut_Success(t *testing.T) {
	in := api.TaskDtoShort{Title: "t", Description: "d", Status: "DONE"}
	b, _ := json.Marshal(in)
	req := httptest.NewRequest(http.MethodPut, "/todos/put/7", bytes.NewReader(b))
	r := httptest.NewRecorder()

	m := &mockPutter{resp: &api.TaskDto{TaskID: "7", Title: "t", Description: "d", Status: "DONE"}, err: nil}

	h := New(testLogger(), m)
	h.ServeHTTP(r, req)

	if r.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", r.Code)
	}
}

func TestPut_InvalidPath(t *testing.T) {
	in := api.TaskDtoShort{Title: "t", Status: "NEW"}
	b, _ := json.Marshal(in)
	req := httptest.NewRequest(http.MethodPut, "/todos/put", bytes.NewReader(b))
	r := httptest.NewRecorder()

	h := New(testLogger(), &mockPutter{})
	h.ServeHTTP(r, req)

	if r.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", r.Code)
	}
}

func TestPut_InvalidIDFormat(t *testing.T) {
	in := api.TaskDtoShort{Title: "t", Status: "NEW"}
	b, _ := json.Marshal(in)
	req := httptest.NewRequest(http.MethodPut, "/todos/put/abc", bytes.NewReader(b))
	r := httptest.NewRecorder()

	h := New(testLogger(), &mockPutter{})
	h.ServeHTTP(r, req)

	if r.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", r.Code)
	}
}

func TestPut_InvalidJSON(t *testing.T) {
	req := httptest.NewRequest(http.MethodPut, "/todos/put/1", bytes.NewReader([]byte("{bad")))
	r := httptest.NewRecorder()

	h := New(testLogger(), &mockPutter{})
	h.ServeHTTP(r, req)

	if r.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", r.Code)
	}
}

func TestPut_MissingTitle(t *testing.T) {
	in := api.TaskDtoShort{Title: "", Status: "NEW"}
	b, _ := json.Marshal(in)
	req := httptest.NewRequest(http.MethodPut, "/todos/put/1", bytes.NewReader(b))
	r := httptest.NewRecorder()

	h := New(testLogger(), &mockPutter{})
	h.ServeHTTP(r, req)

	if r.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", r.Code)
	}
}

func TestPut_InvalidStatus(t *testing.T) {
	in := api.TaskDtoShort{Title: "t", Status: "BAD"}
	b, _ := json.Marshal(in)
	req := httptest.NewRequest(http.MethodPut, "/todos/put/1", bytes.NewReader(b))
	r := httptest.NewRecorder()

	h := New(testLogger(), &mockPutter{})
	h.ServeHTTP(r, req)

	if r.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", r.Code)
	}
}

func TestPut_NotFound(t *testing.T) {
	in := api.TaskDtoShort{Title: "t", Status: "DONE"}
	b, _ := json.Marshal(in)
	req := httptest.NewRequest(http.MethodPut, "/todos/put/9", bytes.NewReader(b))
	r := httptest.NewRecorder()

	h := New(testLogger(), &mockPutter{resp: nil, err: response.ErrNotFound})
	h.ServeHTTP(r, req)

	if r.Code != http.StatusNotFound {
		t.Fatalf("expected 404, got %d", r.Code)
	}
}

func TestPut_ServiceError(t *testing.T) {
	in := api.TaskDtoShort{Title: "t", Status: "DONE"}
	b, _ := json.Marshal(in)
	req := httptest.NewRequest(http.MethodPut, "/todos/put/9", bytes.NewReader(b))
	r := httptest.NewRecorder()

	h := New(testLogger(), &mockPutter{resp: nil, err: io.ErrUnexpectedEOF})
	h.ServeHTTP(r, req)

	if r.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", r.Code)
	}
}
