package domain

import "fmt"

// TODO: Убрать структурные теги
type Status struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

func (s *Status) GetStatuses() []Status {
	return []Status{
		{
			ID: 1, Name: "PENDING",
		},
		{
			ID: 2, Name: "RUNNING",
		},
		{
			ID: 3, Name: "SUCCESS",
		},
		{
			ID: 4, Name: "FAILED",
		},
		{
			ID: 5, Name: "DISABLED",
		},
	}
}

func (s *Status) GetStatusByName(name string) (*Status, error) {
	for _, status := range s.GetStatuses() {
		if status.Name == name {
			return &status, nil
		}
	}
	return nil, fmt.Errorf("no status with name %s", name)
}
