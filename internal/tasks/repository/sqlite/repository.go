package sqlite

type TasksRepository struct {
	Str string
}

func NewTasksRepository() *TasksRepository {
	return &TasksRepository{Str: "Healthy"}
}
