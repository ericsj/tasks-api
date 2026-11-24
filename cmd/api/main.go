package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"github.com/ericsj/tasks-api/internal/httpapi"
	"github.com/ericsj/tasks-api/internal/repository"
	"github.com/ericsj/tasks-api/internal/service"
)

func newHandler() http.Handler {
	repo := repository.NewMemoryTaskRepository()
	service := service.NewTaskService(repo)
	handler := httpapi.NewTaskHandler(service)
	mux := http.NewServeMux()
	handler.Register(mux)
	return mux
}

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	server := &http.Server{
		Addr:              ":" + port,
		Handler:           newHandler(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("API listening on port %s", port)
	log.Fatal(server.ListenAndServe())
}
