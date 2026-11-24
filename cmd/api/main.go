package main

import (
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/ericsj/tasks-api/docs"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	"github.com/ericsj/tasks-api/internal/httpapi"
	"github.com/ericsj/tasks-api/internal/repository"
	"github.com/ericsj/tasks-api/internal/service"
)

func getPort() string {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	return port
}

func newHandler() http.Handler {
	repo := repository.NewMemoryTaskRepository()
	service := service.NewTaskService(repo)
	handler := httpapi.NewTaskHandler(service)
	mux := http.NewServeMux()
	handler.Register(mux)
	mux.Handle("/swagger/", httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
	))
	return mux
}

// @title Tasks API
// @version 1.0
// @description REST API for managing tasks
// @host localhost:8080
// @BasePath /
func main() {
	port := getPort()
	server := &http.Server{
		Addr:              ":" + port,
		Handler:           newHandler(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("API listening on port %s", port)
	log.Fatal(server.ListenAndServe())
}
