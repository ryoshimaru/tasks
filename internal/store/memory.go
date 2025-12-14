package store

import "github.com/art-r00m/tasks-rest-ryoshimaru.git/internal/model"

type Memory interface {
	AddTask(task model.Task)
	GetAll() []model.Task
}
