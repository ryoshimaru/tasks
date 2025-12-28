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
	mem := service.NewMemoryStorage()
	val := validator.New()

	th := &TaskHandler{
		memory:   mem,
		validate: val,
	}

	tests := []struct {
		name     string
		method   string
		wantCode int
		body     interface{}
	}{
		{"valid situation: method POST, valid Title", http.MethodPost, 201, &model.Task{
			Title:    "Not An Empty Title",
			Content:  "Not An Empty Content",
			Status:   "todo",
			Priority: "low",
		}},
		{"invalid situation: method GET", http.MethodGet, 400, &model.Task{}},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			testWriter := httptest.NewRecorder()
			reqBody, _ := json.Marshal(test.body)
			testReq := httptest.NewRequest(test.method, "/tasks", bytes.NewReader(reqBody))
			testReq.Header.Set("Content-Type", "application/json")

			th.HandleCreateTask(testWriter, testReq)

			assert.Equal(t, test.wantCode, testWriter.Code)
			var got model.Task
			_ = json.NewDecoder(testWriter.Body).Decode(&got)
			got.CreatedAt = time.Time{}
			got.DueDate = time.Time{}
			got.UpdatedAt = time.Time{}
			got.CreatedAt = time.Time{}
			got.ID = ""
			assert.Equal(t, got, test.body)
		})
	}
}
