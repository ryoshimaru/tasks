package main

import (
	"log"
	"net/http"

	"github.com/art-r00m/tasks-rest-ryoshimaru.git/internal/handler"
	"github.com/art-r00m/tasks-rest-ryoshimaru.git/internal/middleware"
	"github.com/art-r00m/tasks-rest-ryoshimaru.git/internal/service"
)

// Не забудьте добавить эту строчку
// handler := middleware.CORSMiddleware(mux)

func main() {
	mux := http.NewServeMux()

	mem := service.NewMemoryStorage()
	h := handler.NewTaskHandler(mem)

	mux.HandleFunc("GET /tasks", h.HandleTasks)
	mux.HandleFunc("POST /tasks", h.HandleCreateTask)
	mux.HandleFunc("Get /tasks/{id}", h.HandleTaskByID)
	mux.HandleFunc("PATCH /tasks/{id}", h.HandlePatchTaskByID)
	mux.HandleFunc("DELETE /tasks/{id}", h.HandleDeleteTaskByID)

	handler := middleware.CORSMiddleware(mux)

	log.Println("listening on: 8080")
	log.Fatal(http.ListenAndServe("localhost:8080", handler))
}
