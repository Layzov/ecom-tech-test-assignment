package add

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"ecom-tech-test-assignment/api"
)

type mockAdder struct{}

func (m *mockAdder) AddTaskService(task api.TaskDtoShort) *api.TaskDto {
	return &api.TaskDto{TaskID: "1", Title: task.Title, Description: task.Description, Status: task.Status}
}

func testLogger() *slog.Logger {
	return slog.New(slog.NewTextHandler(io.Discard, nil))
}

func TestAdd_Success(t *testing.T) {
	body := api.TaskDtoShort{Title: "t", Description: "d", Status: "NEW"}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/todos/add", bytes.NewReader(b))
	r := httptest.NewRecorder()

	h := New(testLogger(), &mockAdder{})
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

func TestAdd_MissingTitle(t *testing.T) {
	body := api.TaskDtoShort{Title: "", Description: "d", Status: "NEW"}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/todos/add", bytes.NewReader(b))
	r := httptest.NewRecorder()

	h := New(testLogger(), &mockAdder{})
	h.ServeHTTP(r, req)

	if r.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", r.Code)
	}
}

func TestAdd_InvalidStatus(t *testing.T) {
	body := api.TaskDtoShort{Title: "t", Description: "d", Status: "BAD"}
	b, _ := json.Marshal(body)
	req := httptest.NewRequest(http.MethodPost, "/todos/add", bytes.NewReader(b))
	r := httptest.NewRecorder()

	h := New(testLogger(), &mockAdder{})
	h.ServeHTTP(r, req)

	if r.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", r.Code)
	}
}

func TestAdd_InvalidJSON(t *testing.T) {
	req := httptest.NewRequest(http.MethodPost, "/todos/add", bytes.NewReader([]byte("{invalid")))
	r := httptest.NewRecorder()

	h := New(testLogger(), &mockAdder{})
	h.ServeHTTP(r, req)

	if r.Code != http.StatusBadRequest {
		t.Fatalf("expected 400, got %d", r.Code)
	}
}
