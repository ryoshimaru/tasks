package service

import (
	"github.com/art-r00m/tasks-rest-ryoshimaru.git/internal/model"
)

func (m *MemoryStorage) AddTask(taskToAdd model.Task) {
	m.mu.Lock()
	m.tasks = append(m.tasks, taskToAdd)
	m.mu.Unlock()
}

func (m *MemoryStorage) GetAll() []model.Task {
	return m.tasks
}
