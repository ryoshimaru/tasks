package service

import (
	"sync"

	"github.com/art-r00m/tasks-rest-ryoshimaru.git/internal/model"
)

type MemoryStorage struct {
	mu    sync.Mutex
	tasks []model.Task
}

func NewMemoryStorage() *MemoryStorage {
	return &MemoryStorage{
		mu:    sync.Mutex{},
		tasks: make([]model.Task, 0),
	}
}
