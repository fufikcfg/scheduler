package service

type TasksService struct {
	tasksRepository TasksRepository
}

type TasksRepository interface {
	Health() string
}

func NewTasksService(tasksRepository TasksRepository) *TasksService {
	return &TasksService{tasksRepository: tasksRepository}
}

func (s *TasksService) Health() string {
	return Health()
}
