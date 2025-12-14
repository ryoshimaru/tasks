package handler

import (
	"encoding/json"
	"net/http"
	"sync/atomic"
	"time"

	"github.com/art-r00m/tasks-rest-ryoshimaru.git/internal/model"
	"github.com/art-r00m/tasks-rest-ryoshimaru.git/internal/service"
)

type TaskHandler struct {
	memory    *service.MemoryStorage
	currentID atomic.Int64
}

func NewTaskHandler(s *service.MemoryStorage) *TaskHandler {
	return &TaskHandler{
		memory:    s,
		currentID: atomic.Int64{},
	}
}

func (h *TaskHandler) HandleTasks(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	w.Header().Set("Content-Type", "application/json")

	response := []struct {
		Items      []model.Task `json:"items"`
		TotalPages int          `json:"totalPages"`
	}{
		{h.memory.GetAll(), 1},
	}

	_ = json.NewEncoder(w).Encode(response)

}

func (h *TaskHandler) HandleCreateTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var task model.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		http.Error(w, `{"error": {"message": "Некорректные данные"}}`, http.StatusBadRequest)
	}

	if task.Title == "" {
		http.Error(w, `{"error": {"message": "Название не может быть пустым"}}`, http.StatusBadRequest)
		return
	}

	if task.Status == "" {
		task.Status = "todo"
	}

	h.currentID.Add(1)
	task.ID = int(h.currentID.Load())
	task.CreatedAt = time.Now()

	h.memory.AddTask(task)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(task)
}
