package getall

import (
	"ecom-tech-test-assignment/api"
	req "ecom-tech-test-assignment/pkg/middleware/requestID"
	"ecom-tech-test-assignment/pkg/render"
	"ecom-tech-test-assignment/pkg/response"
	"log/slog"
	"net/http"
)

type AllTasksGetter interface {
	GetAllTasksService() []api.TaskDto
}

type Response struct {
	response.Response
	TaskList []api.TaskDto `json:"tasks_list"`
}

func New(log *slog.Logger, allTasksGetter AllTasksGetter) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		const op = "handlers.tasks.getall.get.New"
		log = log.With(
			slog.String("op", op),
			slog.String("request_id", req.GetReqID(r.Context())),
		)

		taskList := allTasksGetter.GetAllTasksService()

		log.Info("All tasks retrieved", slog.Int("count", len(taskList)))

		responseOK(w, r, &taskList)
	}
}

func responseOK(w http.ResponseWriter, r *http.Request, allTasks *[]api.TaskDto) {
	render.JSON(w, r, Response{
		TaskList: *allTasks,
	})
}
