package cache

import (
	"fmt"
	"sync"
	"testing"
	"time"

	"ecom-tech-test-assignment/internal/models"
)

func TestNewInMemoryCache_InvalidShards(t *testing.T) {
	if _, err := NewInMemoryCache(0); err == nil {
		t.Fatalf("expected error for 0 shards, got nil")
	}
	if _, err := NewInMemoryCache(-1); err == nil {
		t.Fatalf("expected error for negative shards, got nil")
	}
}

func TestCreateGetDelete_Put_GetAll(t *testing.T) {
	c, err := NewInMemoryCache(4)
	if err != nil {
		t.Fatalf("unexpected error creating cache: %v", err)
	}

	c.CreateTask("1", models.Task{Title: "a", Description: "b", Status: models.TASK_PENDING})

	task, err := c.GetTask("1")
	if err != nil {
		t.Fatalf("expected to get task, got err: %v", err)
	}
	if task.Title != "a" || task.Description != "b" {
		t.Fatalf("unexpected task: %+v", task)
	}

	// delete
	if err := c.DeleteTask("1"); err != nil {
		t.Fatalf("unexpected delete error: %v", err)
	}
	if _, err := c.GetTask("1"); err == nil {
		t.Fatalf("expected ErrNotFound after delete, got nil")
	}

	// Put/PutTask
	c.CreateTask("2", models.Task{Title: "x", Description: "y"})
	if _, err := c.PutTask("2", models.Task{Title: "xx", Description: "yy"}); err != nil {
		t.Fatalf("unexpected put error: %v", err)
	}
	p, _ := c.GetTask("2")
	if p.Title != "xx" {
		t.Fatalf("expected updated title, got %s", p.Title)
	}

	// Put non-existent
	if _, err := c.PutTask("no", models.Task{Title: "a"}); err == nil {
		t.Fatalf("expected ErrNotFound for put non-existent, got nil")
	}

	// GetAllTasks
	c.CreateTask("3", models.Task{Title: "t3"})
	all := c.GetAllTasks()
	if len(all) < 2 {
		t.Fatalf("expected at least 2 tasks, got %d", len(all))
	}
}

func TestConcurrentAccess(t *testing.T) {
	c, err := NewInMemoryCache(8)
	if err != nil {
		t.Fatalf("unexpected error creating cache: %v", err)
	}

	wg := sync.WaitGroup{}
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			k := fmt.Sprintf("k%d", i)
			c.CreateTask(k, models.Task{Title: "t", Description: "d"})
			_, _ = c.GetTask(k)
			_ = c.DeleteTask(k)
		}(i)
	}
	// allow goroutines to run
	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()
	select {
	case <-done:
		// ok
	case <-time.After(3 * time.Second):
		t.Fatalf("concurrent operations timed out")
	}
}
