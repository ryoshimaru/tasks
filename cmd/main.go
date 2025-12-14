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

	handler := middleware.CORSMiddleware(mux)

	log.Println("listening on: 3000")
	log.Fatal(http.ListenAndServe("localhost:3000", handler))
}
