package models

type TaskStatus string

const (
	TASK_PENDING TaskStatus = "NEW"
	TASK_IN_PROGRESS TaskStatus = "IN_PROGRESS"
	TASK_COMPLETED TaskStatus = "DONE"
)

type Task struct{
	Title string
	Description string
	Status TaskStatus
}

type TaskShard struct{
	TaskID string
	Title string
	Description string
	Status TaskStatus
}
