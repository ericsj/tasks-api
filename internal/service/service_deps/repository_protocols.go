package service_deps

import (
	"context"

	"github.com/ericsj/tasks-api/internal/domain"
)

type UserRepository interface {
	// if user already exists return user and no error
	// if not return not found error
	GetByEmail(ctx context.Context,email string)(*domain.User, error)
	Create(ctx context.Context, email, passwordHash string) (*domain.FilteredUserAttributes, error)
}

type TaskRepository interface {
	List(ctx context.Context, userId, afterId, limit int) ([]domain.Task, bool, error)
	GetById(ctx context.Context, userId, id int) (domain.Task, error)
	Create(ctx context.Context, task domain.Task) (domain.Task, error)
	Update(ctx context.Context, task domain.Task) (domain.Task, error)
	Delete(ctx context.Context, userId, id int) error
}
