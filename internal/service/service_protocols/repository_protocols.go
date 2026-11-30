package service_protocols

import (
	"context"
	"errors"

	"github.com/ericsj/tasks-api/internal/domain"
)

// User Respository
var ErrUserAlreadyExists = errors.New("User already exists")

type UserRepository interface {
	GetByEmail(ctx context.Context,email, password string)(*domain.User, error)
	Create(ctx context.Context, email, password string)(error)
}

// Task Respository
var ErrNotFound = errors.New("task not found")

type TaskRepository interface {
	List(ctx context.Context, afterId, limit int) ([]domain.Task, bool, error)
	GetById(ctx context.Context, id int) (domain.Task, error)
	Create(ctx context.Context, task domain.Task) (domain.Task, error)
	Update(ctx context.Context, task domain.Task) (domain.Task, error)
	Delete(ctx context.Context, id int) error
}
