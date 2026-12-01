package repository

import (
	"context"
	"errors"
	"os"
	"testing"
	"time"

	"github.com/ericsj/tasks-api/internal/domain"
	"github.com/jackc/pgx/v5/pgxpool"
)

func validateTask(mock domain.Task, returned domain.Task, expectedID int) bool {
	return mock.Title == returned.Title &&
		mock.Description == returned.Description &&
		mock.Done == returned.Done &&
		returned.ID == expectedID
}

func createMocks() (domain.Task, domain.Task, domain.User) {
	userMock := domain.User{
		Id: 1,
		Email: "foo@bar.baz",
		PasswordHash: "jijijijij",
	}
	taskMock := domain.Task{
		Title: "foo",
		Description: "bar",
		Done: false,
		UserID: 1,
	}
	modifiedTaskMock := domain.Task{
		ID: 1,
		Title: "foo2",
		Description: "bar2",
		Done: true,
		UserID: 1,
	}
	return taskMock, modifiedTaskMock, userMock
}

func setupRepos(t *testing.T) (context.Context, *PostgresTaskRepository, *UserPostgresRepository) {
	t.Helper()
	dbUrl := os.Getenv("TEST_DATABASE_URL")
	if dbUrl == "" {
		t.Skip("Database URL not found in environment variables")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10 * time.Second)
	pool, err := pgxpool.New(ctx,dbUrl)
	if err != nil {
		t.Fatalf("Creating pool: %v", err)
	}
	t.Cleanup(cancel)
	t.Cleanup(pool.Close)
	if err := pool.Ping(ctx); err != nil {
		t.Fatalf("Pinging database: %v", err)
	}
	if _, err := pool.Exec(ctx,"TRUNCATE TABLE tasks RESTART IDENTITY"); err != nil {
		t.Fatalf("Cleaning test table: %v", err)
	}
	taskRepo := NewPostgresTaskRepository(pool)
	userRepo := NewPostgresUserRepository(pool)
	return ctx, taskRepo, userRepo
}

func TestPostgresTaskRepositoryList(t *testing.T) {
	taskMock,_,userMock := createMocks()
	ctx, taskRepo, userRepo := setupRepos(t)
	userRepo.Create(ctx, userMock.Email,userMock.PasswordHash)
	created, err := taskRepo.Create(ctx, taskMock)
	if err != nil {
		t.Fatalf("Create(): %v", err)
	}
	if !validateTask(taskMock, created, 1) {
		t.Fatalf("Create(): Returned created task values are not matching the ones given as argument to Create(). Returned task: %#v",created)
	}
	loaded, hasMore, err := taskRepo.List(ctx, 0,1,1)
	if err != nil {
		t.Fatalf("List() task ID: %v. Error: %v", created.ID, err)
	}
	if len(loaded) != 1 {
		t.Fatalf("List() returned a different number of tasks that were created. Tasks: %v", loaded)
	}
	if !validateTask(taskMock, loaded[0], 1) {
		t.Fatalf("List(): task values are not matching the ones given as argument to Create(). Returned task: %#v",created)
	}
	if hasMore != false {
		t.Fatalf("List() Expected hasMore to be false")
	}
}

func TestPostgresTaskRepositoryGetByIdFound(t *testing.T) {
	taskMock,_,userMock := createMocks()
	ctx, taskRepo, userRepo := setupRepos(t)
	userRepo.Create(ctx, userMock.Email,userMock.PasswordHash)
	_, err := taskRepo.Create(ctx, taskMock)
	created, err := taskRepo.Create(ctx, taskMock)
	if err != nil {
		t.Fatalf("Create(): %v", err)
	}
	loaded, err := taskRepo.GetById(ctx, userMock.Id, created.ID)
	if err != nil {
		t.Fatalf("GetById() with valid ID. task ID: %v. Error: %v", created.ID, err)
	}
	if !validateTask(taskMock, loaded, 1) {
		t.Fatalf("GetById() with valid ID.task values are not matching the ones given as argument to Create(). Returned task: %#v",created)
	}
}

func TestPostgresTaskRepositoryGetByIdNotFound(t *testing.T) {
	ctx, taskRepo,_ := setupRepos(t)
	_, err := taskRepo.GetById(ctx, 1, 999)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("GetById() with invalid ID. task ID: %v. Error: %v", 999, err)
	}
}

func TestPostgresTaskRepositoryUpdate(t *testing.T) {
	taskMock, modifiedTaskMock, userMock := createMocks()
	ctx, taskRepo, userRepo := setupRepos(t)
	userRepo.Create(ctx, userMock.Email, userMock.PasswordHash)
	created, err := taskRepo.Create(ctx, taskMock)
	if err != nil {
		t.Fatalf("Create(): %v", err)
	}
	updated, err := taskRepo.Update(ctx, modifiedTaskMock)
	if err != nil {
		t.Fatalf("Update() task ID: %v. Error: %v", updated.ID, err)
	}
	if !validateTask(modifiedTaskMock, updated, 1) {
		t.Fatalf("Update(): task values are not matching the ones given as argument to Update(). Returned task: %#v",created)
	}
	loaded, err := taskRepo.GetById(ctx, userMock.Id, created.ID)
	if err != nil {
		t.Fatalf("Update() task ID: %v. Error: %v", created.ID, err)
	}
	if !validateTask(modifiedTaskMock, loaded, 1) {
		t.Fatalf("Update(): task values are not matching the ones given as argument to Create(). Returned task: %#v",created)
	}
}

func TestPostgresTaskRepositoryDelete(t *testing.T) {
	taskMock,_,userMock := createMocks()
	ctx, taskRepo, userRepo := setupRepos(t)
	userRepo.Create(ctx, userMock.Email, userMock.PasswordHash)
	created, err := taskRepo.Create(ctx, taskMock)
	if err != nil {
		t.Fatalf("Create(): %v", err)
	}
	err = taskRepo.Delete(ctx, userMock.Id, created.ID)
	if err != nil {
		t.Fatalf("Delete() task ID: %v. Error: %v", created.ID, err)
	}
	if _,err := taskRepo.GetById(ctx, userMock.Id, created.ID); err != domain.ErrNotFound {
		t.Fatalf("Delete() task ID: %v: %v", created.ID, err)
	}
}