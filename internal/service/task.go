package service

import (
	"errors"
	"time"

	"github.com/art-r00m/tasks-rest-ryoshimaru.git/internal/model"
)

func (m *MemoryStorage) AddTask(taskToAdd model.Task) {
	m.tasks = append(m.tasks, taskToAdd)
}

func (m *MemoryStorage) GetAll() []model.Task {
	return m.tasks
}

func (m *MemoryStorage) DeleteTask(id string) error {
	tasks := m.GetAll()

	for i, task := range tasks {
		if task.ID == id {
			tasks = append(tasks[:i], tasks[i+1:]...)
			return nil
		}
	}
	return errors.New("не найдено таски по такому id")
}

func (m *MemoryStorage) UpdateTask(id string, updateTask model.Task) (model.Task, error) {
	tasks := m.GetAll()

	for _, task := range tasks {
		if task.ID == id {
			if updateTask.Title != "" {
				task.Title = updateTask.Title
			}
			if updateTask.Content != "" {
				task.Content = updateTask.Content
			}
			if updateTask.Status != "" {
				task.Status = updateTask.Status
			}
			if updateTask.Priority != "" {
				task.Priority = updateTask.Priority
			}
			if len(updateTask.Tags) != 0 {
				task.Tags = make([]string, len(updateTask.Tags))
				copy(task.Tags, updateTask.Tags)
			}
			task.UpdatedAt = time.Now()
			return task, nil
		}
	}

	return model.Task{}, errors.New("wrong id")
}
