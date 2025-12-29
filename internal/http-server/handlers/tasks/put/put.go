package put

import (
	"ecom-tech-test-assignment/api"
	req "ecom-tech-test-assignment/pkg/middleware/requestID"
	"ecom-tech-test-assignment/pkg/render"
	"ecom-tech-test-assignment/pkg/response"
	"ecom-tech-test-assignment/pkg/sl"
	"errors"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
)

type TaskPutter interface {
	PutTaskService(key string, taskDtoShort api.TaskDtoShort) (*api.TaskDto, error)
}

type Request struct {
	api.TaskDtoShort
}

type Response struct {
	response.Response
	Task api.TaskDto `json:"changed_task"`
}

func New(log *slog.Logger, taskPutter TaskPutter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.tasks.put.put.New"
		log = log.With(
			slog.String("op", op),
			slog.String("request_id", req.GetReqID(r.Context())),
		)

		parts := strings.Split(r.URL.Path, "/")
		if len(parts) != 4 {
			log.Error("Invalid request")
			w.WriteHeader(http.StatusBadRequest)
			render.JSON(w, r, response.Error(
				string(response.BAD_REQUEST), "Invalid request"),
			)
			return
		}

		taskID := parts[3]
		if taskID == "" {
			log.Error("Request body is empty")
			w.WriteHeader(http.StatusBadRequest)
			render.JSON(w, r, response.Error(
				string(response.BAD_REQUEST), "request body is empty"),
			)

			return
		}

		taskIdUint, err := strconv.ParseUint(taskID, 10, 64)
		if err != nil {
			log.Error("Invalid task_id format", sl.Err(err))
			w.WriteHeader(http.StatusBadRequest)
			render.JSON(w, r, response.Error(
				string(response.BAD_REQUEST), "invalid task_id format, must be uint64"),
			)

			return
		}

		taskIDStr := strconv.FormatUint(taskIdUint, 10)

		var req Request

		if err := render.DecodeJSON(r.Body, &req); err != nil {
			log.Error("Failed to decode request body", sl.Err(err))
			w.WriteHeader(http.StatusBadRequest)
			render.JSON(w, r, response.Error(
				string(response.BAD_REQUEST), "failed to decode request"),
			)

			return
		}

		log.Info("Request body decoded", slog.Any("request", req))

		if req.Title == "" {
			log.Error("Task title is empty")
			w.WriteHeader(http.StatusBadRequest)
			render.JSON(w, r, response.Error(
				string(response.BAD_REQUEST), "task title is empty"),
			)

			return
		}

		if req.Status != "NEW" && req.Status != "IN_PROGRESS" && req.Status != "DONE" {
			log.Error("Task status is invalid")
			w.WriteHeader(http.StatusBadRequest)
			render.JSON(w, r, response.Error(
				string(response.BAD_REQUEST),
				"task status must be one of NEW, IN_PROGRESS, DONE"),
			)

			return
		}

		task, err := taskPutter.PutTaskService(taskIDStr, req.TaskDtoShort)

		if errors.Is(err, response.ErrNotFound) {
			log.Error("Task not found")
			w.WriteHeader(http.StatusNotFound)
			render.JSON(w, r, response.Error(
				string(response.NOT_FOUND), "task not found"),
			)

			return
		}

		if err != nil {
			log.Error("Failed to put task", sl.Err(err))
			w.WriteHeader(http.StatusInternalServerError)
			render.JSON(w, r, response.Error(
				string(response.FAILED_REQUEST), "failed to put task"),
			)

			return

		}

		log.Info("Task changed successfully", slog.Any("changed_task", task))

		responseOK(w, r, task)
	}
}

func responseOK(w http.ResponseWriter, r *http.Request, task *api.TaskDto) {
	render.JSON(w, r, Response{
		Task: *task,
	})
}
