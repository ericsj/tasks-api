package service

import (
	"context"
	"strings"

	"github.com/ericsj/tasks-api/internal/domain"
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

func (s *TaskService) Create(ctx context.Context, userId int, input domain.CreateTaskInput) (domain.Task, error) {
	input.Title = strings.TrimSpace(input.Title)
	if len(input.Title) == 0 {
		return domain.Task{}, domain.ErrInvalidTaskInput
	}
	task := domain.Task{
		Title:       input.Title,
		Description: strings.TrimSpace(input.Description),
		UserID: userId,
	}
	return s.repo.Create(ctx, task)
}

func (s *TaskService) Get(ctx context.Context, userId, id int) (domain.Task, error) {
	if id <= 0 {
		return domain.Task{}, domain.ErrInvalidTaskInput
	}
	return s.repo.GetById(ctx, userId, id)
}

func (s *TaskService) List(ctx context.Context, userId, afterId, limit int) ([]domain.Task, bool, error) {
	return s.repo.List(ctx, userId, afterId, limit)
}

func (s *TaskService) Update(ctx context.Context, userId, id int, input domain.UpdateTaskInput) (domain.Task, error) {
	input.Title = strings.TrimSpace(input.Title)
	if len(input.Title) == 0 || id <= 0 {
		return domain.Task{}, domain.ErrInvalidTaskInput
	}
	task := domain.Task{
		ID:          id,
		Title:       input.Title,
		Description: strings.TrimSpace(input.Description),
		Done:        input.Done,
		UserID:	 	 userId,
	}
	return s.repo.Update(ctx, task)
}

func (s *TaskService) Delete(ctx context.Context, userId, id int) error {
	if id < 1 {
		return domain.ErrInvalidTaskInput
	}
	return s.repo.Delete(ctx, userId, id)
}

var _ domain.TaskService = (*TaskService)(nil)