package handler

import (
	"encoding/json"
	"errors"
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
		h.sendError(w, service.Bad_request, "bad_request", "Ожидался метод GET", nil)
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
		h.sendError(w, service.Bad_request, "bad_request", "Размер страницы передан в некорректном формате", nil)
		return
	}

	page, err := strconv.Atoi(pageStr)
	if err != nil {
		h.sendError(w, service.Bad_request, "bad_request", "Номер страницы передан в некорректном формате", nil)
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
	} else if sortParametr == "desc" {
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

	response := []struct {
		Items      []model.Task `json:"items"`
		Page       int          `json:"page"`
		PageSize   int          `json:"pageSize"`
		Total      int          `json:"total"`
		TotalPages int          `json:"totalPages"`
	}{
		{paginatedTasks, page, pageSize, total, totalPages},
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	_ = json.NewEncoder(w).Encode(response)

}

func (h *TaskHandler) HandleTaskByID(w http.ResponseWriter, r *http.Request) { // GET /tasks/{id}
	if r.Method != http.MethodGet {
		h.sendError(w, service.Bad_request, "bad_request", "Ожидался метод GET", nil)
		return
	}

	id := r.PathValue("id")

	tasks := h.memory.GetAll()

	for _, task := range tasks {
		if task.ID == id {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(200)
			response := task
			_ = json.NewEncoder(w).Encode(response)
			return
		}
	}

	w.WriteHeader(404)
}

func (h *TaskHandler) HandlePatchTaskByID(w http.ResponseWriter, r *http.Request) { // PATCH /tasks/{id}
	if r.Method != http.MethodPatch {
		h.sendError(w, service.Bad_request, "bad_request", "Ожидался метод PATCH", nil)
		return
	}

	id := r.PathValue("id")
	var task model.Task

	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		h.sendError(w, service.Bad_request, "bad_request", "Переданы некорректные данные", nil)
		return
	}

	validationErrors := make([]model.ErrorDetails, 0, 0)
	containErr := false

	if len(task.Title) > 200 || len(task.Title) < 1 {
		validationErrors = append(validationErrors, model.ErrorDetails{
			Field:   "title",
			Rule:    "rules",
			Message: "название не может быть короче 1 или длинне 200 слов",
		})
		containErr = true
	}

	if len(task.Content) > 5000 {
		validationErrors = append(validationErrors, model.ErrorDetails{
			Field:   "content",
			Rule:    "rules",
			Message: "содержимое таски не может быть длиннее 5000 символов",
		})
		containErr = true
	}

	if containErr == true {
		h.sendError(w, service.Validation_error, "validation_error", service.Validation_error.Error(), validationErrors)
		return
	}

	updatedTask, err := h.memory.UpdateTask(id, task)
	if err != nil {
		if errors.Is(err, service.Not_found) {
			h.sendError(w, service.Not_found, "not_found", service.Not_found.Error(), nil)
			return
		}
		if errors.Is(err, service.Internal_error) {
			h.sendError(w, service.Internal_error, "internal", service.Internal_error.Error(), nil)
			return
		}
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(200)
	_ = json.NewEncoder(w).Encode(updatedTask)

}

func (h *TaskHandler) HandleDeleteTaskByID(w http.ResponseWriter, r *http.Request) { // DELETE /tasks/{id}
	if r.Method != http.MethodDelete {
		h.sendError(w, service.Bad_request, "bad_request", "Ожидался метод DELETE", nil)
		return
	}

	id := r.PathValue("id")

	if err := h.memory.DeleteTask(id); err != nil {
		if errors.Is(err, service.Not_found) {
			h.sendError(w, service.Not_found, "not_found", service.Not_found.Error(), nil)
			return
		}
		if errors.Is(err, service.Internal_error) {
			h.sendError(w, service.Internal_error, "internal", service.Internal_error.Error(), nil)
			return
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

func (h *TaskHandler) HandleCreateTask(w http.ResponseWriter, r *http.Request) { // POST /tasks
	if r.Method != http.MethodPost {
		h.sendError(w, service.Bad_request, "bad_request", "Ожидался метод POST", nil)
		return
	}

	validationErrors := make([]model.ErrorDetails, 0)

	var task model.Task
	if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
		validationErrors = append(validationErrors, model.ErrorDetails{
			Field:   "json",
			Rule:    "rules",
			Message: "Ошибка при попытке конвертировать json в структуру",
		})
	}

	if task.Title == "" {
		validationErrors = append(validationErrors, model.ErrorDetails{
			Field:   "title",
			Rule:    "required",
			Message: "Поле Title не может быть пустым",
		})
	}

	if task.Status == "" {
		task.Status = "todo"
	}

	if err := h.validate.Struct(task); err != nil {
		h.sendError(w, service.Validation_error, "validation_error", "Ошибка валидации данных", validationErrors)
		return
	}

	task.CreatedAt = time.Now()
	task.ID = uuid.NewString()
	h.memory.AddTask(task)

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(201)
	_ = json.NewEncoder(w).Encode(task)
}

func (h *TaskHandler) sendError(w http.ResponseWriter, typeError error, code string, message string, details []model.ErrorDetails) {
	w.Header().Set("Content-Type", "application/json")

	switch typeError {
	case service.Not_found:
		w.WriteHeader(404)
	case service.Bad_request:
		w.WriteHeader(400)
	case service.Internal_error:
		w.WriteHeader(500)
	case service.Invalid_json:
		w.WriteHeader(400)
	case service.Validation_error:
		w.WriteHeader(422)
	}

	response := model.ErrorResponse{}
	response.Error.Code = code
	response.Error.Message = message
	response.Error.Details = details
	response.RequestID = "req-" + uuid.NewString()

	_ = json.NewEncoder(w).Encode(response)
}
