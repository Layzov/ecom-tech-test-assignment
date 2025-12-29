package get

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

type TaskGetter interface {
	GetTaskService(key string) (*api.TaskDto, error)
}

type Response struct {
	response.Response
	Task api.TaskDto `json:"task"`
}

func New(log *slog.Logger, taskGetter TaskGetter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.tasks.get.get.New"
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

		task, err := taskGetter.GetTaskService(taskIDStr)

		if errors.Is(err, response.ErrNotFound) {
			log.Error("Task not found")
			w.WriteHeader(http.StatusNotFound)
			render.JSON(w, r, response.Error(
				string(response.NOT_FOUND), "task not found"),
			)

			return
		}

		if err != nil {
			log.Error("Failed to get task", sl.Err(err))
			w.WriteHeader(http.StatusInternalServerError)
			render.JSON(w, r, response.Error(
				string(response.FAILED_REQUEST), "failed to get task"),
			)

			return

		}

		log.Info("Task found", slog.Any("task", task))

		responseOK(w, r, task)
	}
}

func responseOK(w http.ResponseWriter, r *http.Request, task *api.TaskDto) {
	render.JSON(w, r, Response{
		Task: *task,
	})
}
