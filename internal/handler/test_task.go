package handler

import (
	"testing"

	"github.com/art-r00m/tasks-rest-ryoshimaru.git/internal/model"
	"github.com/art-r00m/tasks-rest-ryoshimaru.git/internal/service"
	"github.com/go-playground/validator/v10"
)

func TestHandleCreateTask(t *testing.T) {
	mem := service.NewMemoryStorage()
	val := validator.New()

	th := &TaskHandler{
		memory:   mem,
		validate: val,
	}

	tests := []struct {
		name     string
		wantCode int
		body     interface{}
	}{
		{"valid situation: method POST, valid Title", 201, &model.Task{
			Title:    "Not An Empty Title",
			Content:  "Not An Empty Content",
			Status:   "todo",
			Priority: "low",
		}},
		{"invalid situation: method GET"},
	}
}
