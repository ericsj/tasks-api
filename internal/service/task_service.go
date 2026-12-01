package service

import (
	"context"
	"strings"

	"github.com/ericsj/tasks-api/internal/domain"
	"github.com/ericsj/tasks-api/internal/httpapi"
	"github.com/ericsj/tasks-api/internal/service/service_deps"
)

type TaskService struct {
	repo service_deps.TaskRepository
}

func NewTaskService(repo service_deps.TaskRepository) *TaskService {
	return &TaskService{
		repo: repo,
	}
}

func (s *TaskService) Create(ctx context.Context, input domain.CreateTaskInput) (domain.Task, error) {
	input.Title = strings.TrimSpace(input.Title)
	if len(input.Title) == 0 {
		return domain.Task{}, httpapi.ErrInvalidInput
	}
	task := domain.Task{
		Title:       input.Title,
		Description: strings.TrimSpace(input.Description),
	}
	return s.repo.Create(ctx, task)
}

func (s *TaskService) Get(ctx context.Context, id int) (domain.Task, error) {
	if id <= 0 {
		return domain.Task{}, httpapi.ErrInvalidInput
	}
	return s.repo.GetById(ctx, id)
}

func (s *TaskService) List(ctx context.Context, afterId, limit int) ([]domain.Task, bool, error) {
	return s.repo.List(ctx, afterId, limit)
}

func (s *TaskService) Update(ctx context.Context, id int, input domain.UpdateTaskInput) (domain.Task, error) {
	input.Title = strings.TrimSpace(input.Title)
	if len(input.Title) == 0 || id <= 0 {
		return domain.Task{}, httpapi.ErrInvalidInput
	}
	task := domain.Task{
		ID:          id,
		Title:       input.Title,
		Description: strings.TrimSpace(input.Description),
		Done:        input.Done,
	}
	return s.repo.Update(ctx, task)
}

func (s *TaskService) Delete(ctx context.Context, id int) error {
	if id < 1 {
		return httpapi.ErrInvalidInput
	}
	return s.repo.Delete(ctx, id)
}
