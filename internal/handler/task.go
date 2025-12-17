package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"github.com/art-r00m/tasks-rest-ryoshimaru.git/internal/model"
	"github.com/art-r00m/tasks-rest-ryoshimaru.git/internal/service"
	"github.com/go-playground/validator/v10"
)

type TaskHandler struct {
	memory    *service.MemoryStorage
	currentID atomic.Int64
	validate  *validator.Validate
}

func NewTaskHandler(s *service.MemoryStorage) *TaskHandler {
	return &TaskHandler{
		memory:    s,
		currentID: atomic.Int64{},
		validate:  validator.New(),
	}
}

func (h *TaskHandler) HandleTasks(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	q := r.URL.Query()

	status := q.Get("status")
	tags := q["tag"]
	search := q.Get("q")
	//sort := q.Get("sort")
	pageStr := q.Get("page")
	pageSizeStr := q.Get("pageSize")

	pageSize, err := strconv.Atoi(pageSizeStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	page, err := strconv.Atoi(pageStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	tasks := h.memory.GetAll()
	filteredTasks := make([]model.Task, 0)

	for _, task := range tasks {
		if status != "" && status != task.Status {
			continue
		}
		if search != "" && !strings.Contains(task.Content, search) && !strings.Contains(task.Title, search) {
			continue
		}
		if !task.IsTaskContainsTags(tags) {
			continue
		}

		filteredTasks = append(filteredTasks, task)
	}

	w.Header().Set("Content-Type", "application/json")

	totalPages := len(filteredTasks)/pageSize + 1

	response := []struct {
		Items      []model.Task `json:"items"`
		Page       int          `json:"page"`
		PageSize   int          `json:"pageSize"`
		Total      int          `json:"total"`
		TotalPages int          `json:"totalPages"`
	}{
		{filteredTasks, page, pageSize, len(filteredTasks), totalPages},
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

	if err := h.validate.Struct(task); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)

		json.NewEncoder(w).Encode(map[string]string{
			"error": err.Error(),
		})
		return
	}

	h.currentID.Add(1)
	task.ID = int(h.currentID.Load())
	task.CreatedAt = time.Now()

	h.memory.AddTask(task)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(task)
}
