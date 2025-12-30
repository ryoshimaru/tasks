package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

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

	handler := middleware.CORSMiddleware(mux)

	server := &http.Server{
		Addr:    ":8080",
		Handler: handler,
	}

	mux.HandleFunc("GET /tasks", h.HandleTasks)
	mux.HandleFunc("POST /tasks", h.HandleCreateTask)
	mux.HandleFunc("Get /tasks/{id}", h.HandleTaskByID)
	mux.HandleFunc("PATCH /tasks/{id}", h.HandlePatchTaskByID)
	mux.HandleFunc("DELETE /tasks/{id}", h.HandleDeleteTaskByID)

	go func() {
		log.Println("Сервер запущен на порту: 8080")
		if err := server.ListenAndServe(); !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Ошибка при попытке запустить сервер: %v", err)
		}
		log.Println("Остановка новых подключений")
	}()

	fmt.Println("Сервер запущен...")

	stopSignal := make(chan os.Signal, 1)
	signal.Notify(stopSignal, syscall.SIGINT, syscall.SIGTERM)
	<-stopSignal

	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Ошибка при остановке сервера: %v", err)
	}
	log.Println("Сервер успешно остановлен")
}
