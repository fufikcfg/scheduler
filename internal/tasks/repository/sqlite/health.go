package sqlite

func (r *TasksRepository) Health() string {
	return r.Str
}
