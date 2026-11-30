package service

import (
	"context"
	"errors"
	"sort"
	"testing"

	"github.com/ericsj/tasks-api/internal/domain"
	"github.com/ericsj/tasks-api/internal/service/service_deps"
)

type fakeTaskRepository struct {
    tasks map[int]domain.Task
    nextID int
}

func newFakeTaskRepository() *fakeTaskRepository {
    return &fakeTaskRepository{
        tasks: make(map[int]domain.Task),
        nextID: 1,
    }
}

func (f *fakeTaskRepository) List(_ context.Context, cursor, limit int) ([]domain.Task, bool, error) {
	result := make([]domain.Task, 0, len(f.tasks))
	for _, task := range f.tasks {
		result = append(result, task)
	}
	sort.Slice(result, func(i, j int) bool {
		return result[i].ID < result[j].ID
	})
	return result, false, nil
}

func (r *fakeTaskRepository) GetById(_ context.Context, id int) (domain.Task, error) {
	task, ok := r.tasks[id]
	if !ok {
		return domain.Task{}, service_deps.ErrNotFound
	}
	return task, nil
}

func (r *fakeTaskRepository) Create(_ context.Context, task domain.Task) (domain.Task, error) {
	task.ID = r.nextID
	r.nextID++
	r.tasks[task.ID] = task
	return task, nil
}

func (r *fakeTaskRepository) Update(_ context.Context, task domain.Task) (domain.Task, error) {
	if _, ok := r.tasks[task.ID]; !ok {
		return domain.Task{}, service_deps.ErrNotFound
	}
	r.tasks[task.ID] = task
	return task, nil
}

func (r *fakeTaskRepository) Delete(_ context.Context, id int) error {
	if _, ok := r.tasks[id]; !ok {
		return service_deps.ErrNotFound
	}
	delete(r.tasks, id)
	return nil
}

func TestCreateTrimsFields(t *testing.T) {
    ctx := context.Background()
    service := NewTaskService(newFakeTaskRepository())
    got, err := service.Create(ctx, domain.CreateTaskInput{
        Title: "  foo ",
        Description: "  bar ",
    })
    if err != nil {
        t.Fatalf("Create() error %v", err)
    }
    if got.Title != "foo" || got.Description != "bar" {
        t.Fatalf("Create() = %#v", got)
    }
    if got.ID != 1 || got.Done {
        t.Fatalf("unexpected created task: %#v", got)
    }
}

func TestCreateRejectsEmptyTitle(t *testing.T) {
    ctx := context.Background()
    service := NewTaskService(newFakeTaskRepository())
    _, err := service.Create(ctx, domain.CreateTaskInput{
        Title: "",
        Description: "  bar ",
    })
    if !errors.Is(err, ErrInvalidInput) {
        t.Fatalf("Create() should throw ErrInvalidInput when title is empty. Error received: %v", err)
    }
}

func TestGetRejectsInvalidID(t *testing.T) {
    ctx := context.Background()
    service := NewTaskService(newFakeTaskRepository())
    _, err := service.Get(ctx, 0)
    if !errors.Is(err, ErrInvalidInput) {
        t.Fatalf("Get() should throw ErrInvalidInput when ID <= 0. Error received: %v", err)
    }
}

func TestGetReturnsFoundTask(t *testing.T) {
    ctx := context.Background()
    service := NewTaskService(newFakeTaskRepository())
    _, err := service.Get(ctx, 1)
    if err != service_deps.ErrNotFound {
        t.Fatalf("Expected to receive not found error. Received error: %v", err)
    }
}

func TestUpdateChangesTask(t *testing.T) {
    ctx := context.Background()
    service := NewTaskService(newFakeTaskRepository())
    _, err := service.Create(ctx, domain.CreateTaskInput{
        Title: "  foo ",
        Description: "  bar ",
    })
    if err != nil {
        t.Fatal(err)
    }
    got, err := service.Update(ctx, 1, domain.UpdateTaskInput{
        Title: "  foo2 ",
        Description: "  bar2 ",
        Done: true,
    })
    if err != nil {
        t.Fatal(err)
    }
    if got.ID != 1 || got.Title != "foo2" || got.Description != "bar2" || got.Done == false {
        t.Fatalf("Create() = %#v", got)
    }
}