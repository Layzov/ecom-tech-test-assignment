package getall

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"ecom-tech-test-assignment/api"
)

type mockAll struct {
	resp []api.TaskDto
}

func (m *mockAll) GetAllTasksService() []api.TaskDto { return m.resp }

func testLogger() *slog.Logger { return slog.New(slog.NewTextHandler(io.Discard, nil)) }

func TestGetAll_ReturnsList(t *testing.T) {
	m := &mockAll{resp: []api.TaskDto{{TaskID: "1"}, {TaskID: "2"}}}
	req := httptest.NewRequest(http.MethodGet, "/todos/get", nil)
	r := httptest.NewRecorder()

	h := New(testLogger(), m)
	h.ServeHTTP(r, req)

	if r.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", r.Code)
	}
	var resp map[string]interface{}
	_ = json.NewDecoder(r.Body).Decode(&resp)
	if arr, ok := resp["tasks_list"].([]interface{}); !ok || len(arr) != 2 {
		t.Fatalf("expected tasks_list length 2, got %+v", resp["tasks_list"])
	}
}
