package repository

import (
	"context"
	"testing"

	"github.com/ericsj/tasks-api/internal/domain"
)

func TestMemoryRepositoryList(t *testing.T) {
    ctx := context.Background()
	repository := NewMemoryTaskRepository()
	_,err := repository.Create(ctx, domain.Task{
		ID: 1,
		Title: "foo",
		Description: "bar",
	})
	if err != nil {
		t.Fatal(err)

	}
	tasks, err := repository.List(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(tasks) != 1 {
		t.Fatalf("List() should return exactly one task. Received: %#v", tasks)
	}
	firstTask := tasks[0]
	if firstTask.Title != "foo" || firstTask.Description != "bar" || firstTask.ID != 1 || firstTask.Done != false {
		t.Fatalf("List() first task returned should have properties matching the create input. Received: %#v", firstTask)
	}
}

func TestMemoryRepositoryCreate(t *testing.T) {
    ctx := context.Background()
	repository := NewMemoryTaskRepository()
	got,err := repository.Create(ctx, domain.Task{
		ID: 1,
		Title: "foo",
		Description: "bar",
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "foo" || got.Description != "bar" || got.ID != 1 || got.Done != false {
		t.Fatalf("Create() should return the created task. Received: %#v", got)
	}
}

func TestMemoryRepositoryUpdateFoundTask(t *testing.T) {
    ctx := context.Background()
	repository := NewMemoryTaskRepository()
	_,err := repository.Create(ctx, domain.Task{
		ID: 1,
		Title: "foo",
		Description: "bar",
	})
	if err != nil {
		t.Fatal(err)
	}
	got,err := repository.Update(ctx, domain.Task{
		ID: 1,
		Title: "foo2",
		Description: "bar2",
		Done: true,
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "foo2" || got.Description != "bar2" || got.ID != 1 || got.Done != true {
		t.Fatalf("Update() should update the task. Received: %#v", got)
	}
}

func TestMemoryRepositoryUpdateNotFoundTask(t *testing.T) {
    ctx := context.Background()
	repository := NewMemoryTaskRepository()
	got,err := repository.Update(ctx, domain.Task{
		ID: 1,
		Title: "foo2",
		Description: "bar2",
		Done: true,
	})
	if err != ErrNotFound {
		t.Fatalf("Update() error: %#v; want ErrNotFound", got)
	}
}

func TestMemoryRepositoryGetByIdFoundTask(t *testing.T) {
    ctx := context.Background()
	repository := NewMemoryTaskRepository()
	_,err := repository.Create(ctx, domain.Task{
		ID: 1,
		Title: "foo",
		Description: "bar",
	})
	if err != nil {
		t.Fatal(err)
	}
	got,err := repository.GetById(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	if got.Title != "foo" || got.Description != "bar" || got.ID != 1 || got.Done != false {
		t.Fatalf("GetById should return the correct task. Received: %#v", got)
	}
}

func TestMemoryRepositoryGetByIdNotFoundTask(t *testing.T) {
    ctx := context.Background()
	repository := NewMemoryTaskRepository()
	_,err := repository.GetById(ctx, 1)
	if err != ErrNotFound {
		t.Fatalf("Expected to receive not found error. Error: %#v", err)
	}
}

func TestMemoryRepositoryDelete(t *testing.T) {
    ctx := context.Background()
	repository := NewMemoryTaskRepository()
	_,err := repository.Create(ctx, domain.Task{
		ID: 1,
		Title: "foo",
		Description: "bar",
	})
	if err != nil {
		t.Fatal(err)
	}
	err = repository.Delete(ctx, 1)
	if err != nil {
		t.Fatal(err)
	}
	_, err = repository.GetById(ctx, 1)
	if err != ErrNotFound {
		t.Fatalf("Delete() should delete the existing task")
	}
}