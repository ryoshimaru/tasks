package handler

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/art-r00m/tasks-rest-ryoshimaru.git/internal/model"
	"github.com/art-r00m/tasks-rest-ryoshimaru.git/internal/service"
	"github.com/go-playground/assert/v2"
	"github.com/go-playground/validator/v10"
)

func TestHandleCreateTask(t *testing.T) {

	tests := []struct {
		name     string
		method   string
		wantCode int
		body     interface{}
		wantBody interface{}
	}{
		{"valid situation: method POST, valid Title", http.MethodPost, 201, &model.Task{
			Title:    "Not An Empty Title",
			Content:  "Not An Empty Content",
			Status:   "todo",
			Priority: "low",
		}, model.Task{
			Title:    "Not An Empty Title",
			Content:  "Not An Empty Content",
			Status:   "todo",
			Priority: "low",
		}},
		{"invalid situation: method GET", http.MethodGet, 400, &model.Task{}, model.Task{}},
		{"invalid situation: empty JSON", http.MethodPost, 422, &model.Task{}, model.Task{}},
		{"invalid situation: empty Title", http.MethodPost, 422, model.Task{
			Title:    "",
			Content:  "Not An Empty",
			Status:   "todo",
			Priority: "high",
		}, &model.Task{}},
		{"valid situation: empty status -> default: `todo`", http.MethodPost, 201, &model.Task{
			Title:    "Title",
			Content:  "Content",
			Priority: "low",
		}, &model.Task{
			Title:    "Title",
			Content:  "Content",
			Status:   "todo",
			Priority: "low",
		}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			mem := service.NewMemoryStorage()
			val := validator.New()

			th := &TaskHandler{
				memory:   mem,
				validate: val,
			}
			testWriter := httptest.NewRecorder()
			reqBody, _ := json.Marshal(test.body)
			testReq := httptest.NewRequest(test.method, "/tasks", bytes.NewReader(reqBody))
			testReq.Header.Set("Content-Type", "application/json")

			th.HandleCreateTask(testWriter, testReq)

			assert.Equal(t, test.wantCode, testWriter.Code)
			var got model.Task
			_ = json.NewDecoder(testWriter.Body).Decode(&got)
			got.DueDate = time.Time{}
			got.UpdatedAt = time.Time{}
			got.CreatedAt = time.Time{}
			got.ID = ""
			assert.Equal(t, got, test.wantBody)
		})
	}
}

func TestHandleDeleteTaskByID(t *testing.T) {
	tests := []struct {
		name     string
		deleteID string
		wantCode int
	}{
		{"valid situation: id exists and actually got deleted", "1", http.StatusNoContent},
		{"invalid situation: id doesnt exists", "123", http.StatusNotFound},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			mem := service.NewMemoryStorage()
			val := validator.New()

			th := &TaskHandler{
				memory:   mem,
				validate: val,
			}

			testWriter := httptest.NewRecorder()
			testRequest := httptest.NewRequest(http.MethodDelete, "/tasks/", nil)
			testRequest.SetPathValue("id", test.deleteID)

			taskToDelete := &model.Task{
				ID:        "1",
				Title:     "Title To Delete",
				Content:   "Content To Delete",
				Status:    "todo",
				Priority:  "low",
				Tags:      []string{"1", "2"},
				DueDate:   time.Time{},
				CreatedAt: time.Time{},
				UpdatedAt: time.Time{},
			}
			mem.AddTask(*taskToDelete)

			th.HandleDeleteTaskByID(testWriter, testRequest)

			assert.Equal(t, test.wantCode, testWriter.Code)
		})
	}
}
