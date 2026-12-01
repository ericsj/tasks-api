package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	_ "github.com/ericsj/tasks-api/docs"
	"github.com/jackc/pgx/v5/pgxpool"
	httpSwagger "github.com/swaggo/http-swagger/v2"

	"github.com/ericsj/tasks-api/internal/auth"
	"github.com/ericsj/tasks-api/internal/httpapi"
	"github.com/ericsj/tasks-api/internal/repository"
	"github.com/ericsj/tasks-api/internal/service"
	"github.com/joho/godotenv"
)

func getPort() string {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	return port
}

// @title Tasks API
// @version 1.0
// @description REST API for managing tasks
// @host localhost:8080
// @BasePath /
func main () {
	err :=  godotenv.Load()
	if err != nil {log.Println(".env file could not be loaded")}
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func newHttpHandler(pool *pgxpool.Pool) http.Handler {
	// repositories assembly
	taskRepo := repository.NewPostgresTaskRepository(pool)
	userRepo := repository.NewPostgresUserRepository(pool)
	// infra assembly
	tokenManager, err := auth.NewTokenManager(os.Getenv("JWT_SECRET_B64"))
	if err != nil {log.Fatal(err)}
	bcryptAdapter := auth.NewBrcyptAdapter()
	// services assembly
	taskService := service.NewTaskService(taskRepo)
	authService := service.NewAuthService(userRepo,tokenManager,bcryptAdapter)
	taskHandler := httpapi.NewTaskHandler(taskService)
	authHandler := httpapi.NewAuthHandler(authService)
	mux := http.NewServeMux()
	taskHandler.Register(mux)
	authHandler.Register(mux)
	mux.Handle("/swagger/", httpSwagger.Handler(
		httpSwagger.URL("/swagger/doc.json"),
	))
	return mux
}

func run() error {
	dbUrl := os.Getenv("DATABASE_URL")
	if dbUrl == "" {
		return fmt.Errorf("Database URL not found in environment variables")
	}
	pool, err := pgxpool.New(context.Background(), dbUrl)
	if err != nil {
		return fmt.Errorf("Cannot connect to database, Error: %w", err)
	}
	defer pool.Close()
	pingCtx, cancel := context.WithTimeout(context.Background(), 5 * time.Second)
	defer cancel()
	if err := pool.Ping(pingCtx); err != nil {
		return fmt.Errorf("Error in Postgres connection: %w", err)
	}
	port := getPort()
	server := &http.Server{
		Addr:              ":" + port,
		Handler:           newHttpHandler(pool),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("API listening on port %s", port)
	log.Fatal(server.ListenAndServe())
	return nil
}
