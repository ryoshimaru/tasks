package service

import (
	"github.com/art-r00m/tasks-rest-ryoshimaru.git/internal/model"
)

type MemoryStorage struct {
	tasks []model.Task
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		tasks: make([]model.Task, 0),
	}
}
