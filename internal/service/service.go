package service

import (
	"ecom-tech-test-assignment/api"
	"ecom-tech-test-assignment/internal/models"
	"ecom-tech-test-assignment/pkg/response"
	"errors"
	"fmt"
	"strconv"
	"sync/atomic"
)

type TaskService struct {
	storage InMemoryCache
}

type InMemoryCache interface {
	CreateTask(key string, task models.Task)
	GetTask(k string) (*models.Task, error)
	DeleteTask(k string) error
	GetAllTasks() []models.TaskShard
	PutTask(k string, v models.Task) (*models.Task, error)
}

func NewTaskService(storage InMemoryCache) *TaskService {
	return &TaskService{
		storage: storage,
	}
}

var idCounter uint64

func nextID() string {
	key := atomic.AddUint64(&idCounter, 1)
	return strconv.FormatUint(key, 10)
}

func (ts *TaskService) AddTaskService(task api.TaskDtoShort) *api.TaskDto {
	const op = "service.TaskService.AddTask"

	key := nextID()

	taskModel := models.Task{
		Title:       task.Title,
		Description: task.Description,
		Status:      models.TaskStatus(task.Status),
	}

	ts.storage.CreateTask(key, taskModel)
	return &api.TaskDto{
		TaskID:      key,
		Title:       task.Title,
		Description: task.Description,
		Status:      string(task.Status),
	}
}

func (ts *TaskService) GetTaskService(key string) (*api.TaskDto, error) {
	const op = "service.TaskService.GetTask"

	task, err := ts.storage.GetTask(key)

	if err != nil {
		if errors.Is(err, response.ErrNotFound) {
			return nil, fmt.Errorf("%s: %w", op, response.ErrNotFound)
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	return &api.TaskDto{
		TaskID:      key,
		Title:       task.Title,
		Description: task.Description,
		Status:      string(task.Status),
	}, nil
}

func (ts *TaskService) DeleteTaskService(key string) error {
	const op = "service.TaskService.DeleteTask"

	err := ts.storage.DeleteTask(key)
	if err != nil {
		if errors.Is(err, response.ErrNotFound) {
			return fmt.Errorf("%s: %w", op, response.ErrNotFound)
		}
		return fmt.Errorf("%s: %w", op, err)
	}

	return nil
}

func (ts *TaskService) GetAllTasksService() []api.TaskDto {
	const op = "service.TaskService.GetAllTasks"

	tasksShards := ts.storage.GetAllTasks()
	var tasksDto []api.TaskDto
	for _, taskShard := range tasksShards {
		taskDto := api.TaskDto{
			TaskID:      taskShard.TaskID,
			Title:       taskShard.Title,
			Description: taskShard.Description,
			Status:      string(taskShard.Status),
		}
		tasksDto = append(tasksDto, taskDto)
	}

	return tasksDto
}

func (ts *TaskService) PutTaskService(key string, taskDtoShort api.TaskDtoShort) (*api.TaskDto, error) {
	const op = "service.TaskService.PutTaskService"

	taskModel := models.Task{
		Title:       taskDtoShort.Title,
		Description: taskDtoShort.Description,
		Status:      models.TaskStatus(taskDtoShort.Status),
	}

	task, err := ts.storage.PutTask(key, taskModel)
	if err != nil {
		if errors.Is(err, response.ErrNotFound) {
			return nil, fmt.Errorf("%s: %w", op, response.ErrNotFound)
		}
		return nil, fmt.Errorf("%s: %w", op, err)
	}

	taskDto := api.TaskDto{
		TaskID:      key,
		Title:       task.Title,
		Description: task.Description,
		Status:      string(task.Status),
	}

	return &taskDto, nil
}
