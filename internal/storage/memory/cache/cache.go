package cache

import (
	"ecom-tech-test-assignment/internal/models"
	"ecom-tech-test-assignment/pkg/response"
	"fmt"
	"hash/fnv"
	"sync"
)

type Cache interface {
	Set(k string, v models.Task)
	Get(k string) (models.Task, bool)
	Delete(k string)
}

type Shard struct {
	data map[string]models.Task
	mu   sync.RWMutex
}

func (s *Shard) Set(k string, v models.Task) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.data[k] = v
}

func (s *Shard) Get(k string) (models.Task, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	data, ok := s.data[k]
	return data, ok
}

func (s *Shard) Delete(k string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	delete(s.data, k)
}

func hasher(k string) int {
	h := fnv.New32a()
	_, _ = h.Write([]byte(k))
	return int(h.Sum32())
}

type InMemoryCache struct {
	shards []Shard
}

func NewInMemoryCache(numShards int) (*InMemoryCache, error) {
	const op = "storage.memory.cache.cache.NewInMemoryCache"
	if numShards <= 0 {
		return nil, fmt.Errorf("%s: %s", op, "number of shards must be greater than zero")
	}
	shards := make([]Shard, 0, numShards)
	for i := 0; i < numShards; i++ {
		shards = append(shards, Shard{
			data: make(map[string]models.Task),
		})
	}

	return &InMemoryCache{
		shards: shards,
	}, nil
}

func (c *InMemoryCache) CreateTask(k string, v models.Task) {
	const op = "storage.memory.cache.cache.CreateTask"

	shardID := hasher(k) % len(c.shards)
	c.shards[shardID].Set(k, v)

}

func (c *InMemoryCache) GetTask(k string) (*models.Task, error) {
	const op = "storage.memory.cache.cache.GetTask"

	shardID := hasher(k) % len(c.shards)
	v, ok := c.shards[shardID].Get(k)
	if !ok {
		return nil, fmt.Errorf("%s: %w", op, response.ErrNotFound)
	}

	return &v, nil
}

func (c *InMemoryCache) DeleteTask(k string) error {
	const op = "storage.memory.cache.cache.DeleteTask"

	shardID := hasher(k) % len(c.shards)
	_, ok := c.shards[shardID].Get(k)
	if !ok {
		return fmt.Errorf("%s: %w", op, response.ErrNotFound)
	}

	c.shards[shardID].Delete(k)

	return nil
}

func (c *InMemoryCache) GetAllTasks() []models.TaskShard {
	const op = "storage.memory.cache.cache.GetAllTasks"
	var all []models.TaskShard

	for i := range c.shards {
		shard := &c.shards[i]

		shard.mu.RLock()
		defer shard.mu.RUnlock()

		for k, task := range shard.data {
			taskShard := models.TaskShard{
				TaskID:      k,
				Title:       task.Title,
				Description: task.Description,
				Status:      task.Status,
			}
			all = append(all, taskShard)
		}
	}

	return all
}

func (c *InMemoryCache) PutTask(k string, v models.Task) (*models.Task, error) {
	const op = "storage.memory.cache.cache.PutTask"

	shardID := hasher(k) % len(c.shards)
	_, ok := c.shards[shardID].Get(k)
	if !ok {
		return nil, fmt.Errorf("%s: %w", op, response.ErrNotFound)
	}

	c.shards[shardID].Set(k, v)

	return &v, nil
}
