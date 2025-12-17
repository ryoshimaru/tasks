package model

import (
	"time"
)

func (t *Task) IsTaskContainsTags(tags []string) bool {
	if len(tags) == 0 {
		return false
	}

	m := make(map[string]struct{}, len(t.Tags))

	for _, tag := range t.Tags {
		m[tag] = struct{}{}
	}

	for _, tag := range tags {
		if _, ok := m[tag]; !ok {
			return false
		}
	}

	return true
}

type Task struct {
	ID        string    `json:"id"`
	Title     string    `json:"title" validate:"required,min=1,max=200"`
	Content   string    `json:"content" validate:"required,max=500"`
	Status    string    `json:"status" validate:"required,oneof=todo in_progress done"`
	Priority  string    `json:"priority" validate:"required,oneof=low normal high"`
	Tags      []string  `json:"tags" validate:"max=10,dive,required,max=32"`
	DueDate   time.Time `json:"dueDate"`
	CreatedAt time.Time `json:"createdAt"`
	UpdatedAt time.Time `json:"updatedAt"`
}
