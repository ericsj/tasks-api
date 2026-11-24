package service

import (
	"errors"
	"strings"

	"github.com/ericsj/tasks-api/internal/domain"
	"github.com/ericsj/tasks-api/internal/repository"
)

var ErrInvalidInput = errors.New("invalid task input")

type TaskService struct {
	repo repository.TaskRepository
}

func NewTaskService(repo repository.TaskRepository) *TaskService {
	return &TaskService{
		repo: repo,
	}
}

func (s *TaskService) Create(input domain.CreateTaskInput) (domain.Task, error) {
	input.Title = strings.TrimSpace(input.Title)
	if len(input.Title) == 0 {
		return domain.Task{}, ErrInvalidInput
	}
	task := domain.Task{
		Title:       input.Title,
		Description: strings.TrimSpace(input.Description),
	}
	return s.repo.Create(task)
}

func (s *TaskService) Get(id int) (domain.Task, error) {
	if id <= 0 {
		return domain.Task{}, ErrInvalidInput
	}
	return s.repo.GetById(id)
}

func (s *TaskService) List() ([]domain.Task, error) {
	return s.repo.List()
}

func (s *TaskService) Update(id int, input domain.UpdateTaskInput) (domain.Task, error) {
	input.Title = strings.TrimSpace(input.Title)
	if len(input.Title) == 0 || id <= 0 {
		return domain.Task{}, ErrInvalidInput
	}
	task := domain.Task{
		ID:          id,
		Title:       input.Title,
		Description: strings.TrimSpace(input.Description),
		Done:        input.Done,
	}
	return s.repo.Update(task)
}

func (s *TaskService) Delete(id int) error {
	if id < 1 {
		return ErrInvalidInput
	}
	return s.repo.Delete(id)
}
