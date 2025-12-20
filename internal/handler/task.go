package handler

import (
	"encoding/json"
	"net/http"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/art-r00m/tasks-rest-ryoshimaru.git/internal/model"
	"github.com/art-r00m/tasks-rest-ryoshimaru.git/internal/service"
	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

type TaskHandler struct {
	memory   *service.MemoryStorage
	validate *validator.Validate
}

func NewTaskHandler(s *service.MemoryStorage) *TaskHandler {
	return &TaskHandler{
		memory:   s,
		validate: validator.New(),
	}
}

func (h *TaskHandler) HandleTasks(w http.ResponseWriter, r *http.Request) { // GET /tasks
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	q := r.URL.Query()

	status := q.Get("status")
	tags := q["tag"]
	search := q.Get("q")
	sortParametr := q.Get("sort")
	pageStr := q.Get("page")
	pageSizeStr := q.Get("pageSize")

	if pageStr == "" {
		pageStr = "1"
	}
	if pageSizeStr == "" {
		pageSizeStr = "10"
	}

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

	if sortParametr == "asc" {
		sort.Slice(filteredTasks, func(i, j int) bool {
			return filteredTasks[i].CreatedAt.Before(filteredTasks[j].CreatedAt)
		})
	} else {
		sort.Slice(filteredTasks, func(i, j int) bool {
			return filteredTasks[i].CreatedAt.After(filteredTasks[j].CreatedAt)
		})
	}

	total := len(filteredTasks)
	totalPages := (total + pageSize - 1) / pageSize

	start := (page - 1) * pageSize
	end := start + pageSize

	if start > total {
		start = total
	}
	if end > total {
		end = total
	}

	paginatedTasks := filteredTasks[start:end]

	w.Header().Set("Content-Type", "application/json")

	response := []struct {
		Items      []model.Task `json:"items"`
		Page       int          `json:"page"`
		PageSize   int          `json:"pageSize"`
		Total      int          `json:"total"`
		TotalPages int          `json:"totalPages"`
	}{
		{paginatedTasks, page, pageSize, total, totalPages},
	}

	_ = json.NewEncoder(w).Encode(response)

}

func (h *TaskHandler) HandleTaskByID(w http.ResponseWriter, r *http.Request) { // GET /tasks/{id}
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	id := r.PathValue("id")

	tasks := h.memory.GetAll()

	for _, task := range tasks {
		if task.ID == id {
			w.Header().Set("Content-Type", "application/json")
			response := task
			_ = json.NewEncoder(w).Encode(response)
			return
		}
	}

	w.WriteHeader(http.StatusNotFound)
}

func (h *TaskHandler) HandlePatchTaskByID(w http.ResponseWriter, r *http.Request) { // PATCH /tasks/{id}
	if r.Method != http.MethodPatch {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	id := r.PathValue("id")
	var task model.Task

	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	updatedTask, err := h.memory.UpdateTask(id, task)
	if err != nil {
		w.WriteHeader(http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusOK)
	w.Header().Set("Content-Type", "application/json")
	_ = json.NewEncoder(w).Encode(updatedTask)

}

func (h *TaskHandler) HandleDeleteTaskByID(w http.ResponseWriter, r *http.Request) { // DELETE /tasks/{id}
	if r.Method != http.MethodDelete {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	id := r.PathValue("id")

	if err := h.memory.DeleteTask(id); err != nil {
		w.WriteHeader(http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *TaskHandler) HandleCreateTask(w http.ResponseWriter, r *http.Request) { // POST /tasks
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var task model.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		http.Error(w, `{"error": {"message": "Некорректные данные"}}`, http.StatusUnprocessableEntity)
	}

	if task.Title == "" {
		http.Error(w, `{"error": {"message": "Название не может быть пустым"}}`, http.StatusUnprocessableEntity)
		return
	}

	if task.Status == "" {
		task.Status = "todo"
	}

	if err := h.validate.Struct(task); err != nil {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnprocessableEntity)

		json.NewEncoder(w).Encode(map[string]string{
			"error": err.Error(),
		})
		return
	}

	task.CreatedAt = time.Now()
	task.ID = uuid.NewString()
	h.memory.AddTask(task)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(task)
}
