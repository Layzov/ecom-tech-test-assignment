package add

import (
	"ecom-tech-test-assignment/api"
	req "ecom-tech-test-assignment/pkg/middleware/requestID"
	"ecom-tech-test-assignment/pkg/render"
	"ecom-tech-test-assignment/pkg/response"
	"ecom-tech-test-assignment/pkg/sl"
	"log/slog"
	"net/http"
)

type TaskAdder interface {
	AddTaskService(task api.TaskDtoShort) *api.TaskDto
}

type Request struct {
	api.TaskDtoShort
}

type Response struct {
	response.Response
	Task api.TaskDto `json:"task"`
}

func New(log *slog.Logger, taskAdder TaskAdder) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.tasks.add.add.New"
		log = log.With(
			slog.String("op", op),
			slog.String("request_id", req.GetReqID(r.Context())),
		)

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

		task := taskAdder.AddTaskService(req.TaskDtoShort)

		log.Info("Task added successfully", slog.Any("task", task))

		responseOK(w, r, task)
	}
}

func responseOK(w http.ResponseWriter, r *http.Request, task *api.TaskDto) {
	render.JSON(w, r, Response{
		Task: *task,
	})
}
