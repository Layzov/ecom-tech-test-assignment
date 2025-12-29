package service

import (
	"errors"
	"sync"
	"sync/atomic"
	"testing"

	"ecom-tech-test-assignment/api"
	"ecom-tech-test-assignment/internal/models"
	"ecom-tech-test-assignment/pkg/response"
)

type mockStorage struct {
	mu    sync.Mutex
	store map[string]models.Task
}

func newMockStorage() *mockStorage {
	return &mockStorage{
		store: make(map[string]models.Task),
	}
}

func (m *mockStorage) CreateTask(key string, task models.Task) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.store[key] = task
}

func (m *mockStorage) GetTask(k string) (*models.Task, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	v, ok := m.store[k]
	if !ok {
		return nil, response.ErrNotFound
	}
	return &v, nil
}

func (m *mockStorage) DeleteTask(k string) error {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.store[k]; !ok {
		return response.ErrNotFound
	}
	delete(m.store, k)
	return nil
}

func (m *mockStorage) GetAllTasks() []models.TaskShard {
	m.mu.Lock()
	defer m.mu.Unlock()
	res := make([]models.TaskShard, 0, len(m.store))
	for k, v := range m.store {
		res = append(res, models.TaskShard{
			TaskID:      k,
			Title:       v.Title,
			Description: v.Description,
			Status:      v.Status,
		})
	}
	return res
}

func (m *mockStorage) PutTask(k string, v models.Task) (*models.Task, error) {
	m.mu.Lock()
	defer m.mu.Unlock()
	if _, ok := m.store[k]; !ok {
		return nil, response.ErrNotFound
	}
	m.store[k] = v
	val := m.store[k]
	return &val, nil
}

func TestAddTaskService(t *testing.T) {
	atomic.StoreUint64(&idCounter, 0)
	m := newMockStorage()
	ts := NewTaskService(m)

	in := api.TaskDtoShort{Title: "T1", Description: "D1", Status: "NEW"}
	d := ts.AddTaskService(in)
	if d == nil {
		t.Fatalf("expected dto, got nil")
	}
	if d.TaskID != "1" {
		t.Fatalf("expected id 1, got %s", d.TaskID)
	}
	if d.Title != in.Title || d.Description != in.Description || d.Status != in.Status {
		t.Fatalf("mismatch fields: %+v vs %+v", d, in)
	}
	
	if _, err := m.GetTask(d.TaskID); err != nil {
		t.Fatalf("expected task to be stored, got err %v", err)
	}
}

func TestGetTaskService(t *testing.T) {
	m := newMockStorage()
	m.CreateTask("42", models.Task{Title: "X", Description: "Y", Status: models.TASK_PENDING})
	ts := NewTaskService(m)

	d, err := ts.GetTaskService("42")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if d.TaskID != "42" || d.Title != "X" {
		t.Fatalf("unexpected dto: %+v", d)
	}
}

func TestGetTaskService_NotFound(t *testing.T) {
	m := newMockStorage()
	ts := NewTaskService(m)

	_, err := ts.GetTaskService("nope")
	if err == nil {
		t.Fatalf("expected error, got nil")
	}
	if !errors.Is(err, response.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestDeleteTaskService(t *testing.T) {
	m := newMockStorage()
	m.CreateTask("9", models.Task{Title: "A"})
	ts := NewTaskService(m)

	if err := ts.DeleteTaskService("9"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if _, err := m.GetTask("9"); !errors.Is(err, response.ErrNotFound) {
		t.Fatalf("expected ErrNotFound after delete, got %v", err)
	}
}

func TestDeleteTaskService_NotFound(t *testing.T) {
	m := newMockStorage()
	ts := NewTaskService(m)

	if err := ts.DeleteTaskService("x"); !errors.Is(err, response.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}

func TestGetAllTasksService(t *testing.T) {
	m := newMockStorage()
	m.CreateTask("1", models.Task{Title: "a", Description: "d", Status: models.TASK_PENDING})
	m.CreateTask("2", models.Task{Title: "b", Description: "e", Status: models.TASK_COMPLETED})
	ts := NewTaskService(m)

	all := ts.GetAllTasksService()
	if len(all) != 2 {
		t.Fatalf("expected 2 tasks, got %d", len(all))
	}

	ids := map[string]bool{}
	for _, v := range all {
		ids[v.TaskID] = true
	}
	if !ids["1"] || !ids["2"] {
		t.Fatalf("unexpected ids: %+v", all)
	}
}

func TestPutTaskService(t *testing.T) {
	m := newMockStorage()
	m.CreateTask("7", models.Task{Title: "old", Description: "old"})
	ts := NewTaskService(m)

	in := api.TaskDtoShort{Title: "new", Description: "newdesc", Status: "DONE"}
	d, err := ts.PutTaskService("7", in)
	if err != nil {
		t.Fatalf("unexpected err: %v", err)
	}
	if d.TaskID != "7" || d.Title != in.Title || d.Description != in.Description || d.Status != in.Status {
		t.Fatalf("unexpected dto: %+v", d)
	}
}

func TestPutTaskService_NotFound(t *testing.T) {
	m := newMockStorage()
	ts := NewTaskService(m)

	in := api.TaskDtoShort{Title: "x"}
	if _, err := ts.PutTaskService("no", in); !errors.Is(err, response.ErrNotFound) {
		t.Fatalf("expected ErrNotFound, got %v", err)
	}
}
