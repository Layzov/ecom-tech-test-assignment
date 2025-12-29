package api

type TaskDto struct {
	TaskID  string `json:"task_id"`
	Title   string `json:"title"`
	Description string `json:"description"`
	Status  string `json:"status"`
}

type TaskDtoShort struct {
	Title   string `json:"title"`
	Description string `json:"description"`
	Status  string `json:"status"`
}