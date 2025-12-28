package service

import (
	"errors"
	"time"

	"github.com/art-r00m/tasks-rest-ryoshimaru.git/internal/model"
)

var (
	Not_found        = errors.New("Ресурс не найден")
	Invalid_json     = errors.New("Неверный формат JSON")
	Validation_error = errors.New("Ошибка валидации полей")
	Bad_request      = errors.New("Некорректные параметры запроса")
	Internal_error   = errors.New("Внутренная ошибка сервера")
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
	return Not_found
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

	return model.Task{}, Not_found
}
