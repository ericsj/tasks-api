package main

import (
	"fmt"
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
	formattedUrl := fmt.Sprintf("http://localhost:%s/swagger/doc.json",getPort())
	mux.Handle("/swagger/", httpSwagger.Handler(
		httpSwagger.URL(formattedUrl),
	))
	return mux
}

// @title Tasks API
// @version 1.0
// @description REST API for managing tasks
// @host localhost:8080
// @BasePath /
func main() {
	server := &http.Server{
		Addr:              ":" + getPort(),
		Handler:           newHandler(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("API listening on port %s", getPort())
	log.Fatal(server.ListenAndServe())
}
