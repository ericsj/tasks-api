package domain

import (
	"context"
)

type AuthService interface {
	Register(ctx context.Context, email, password string) (*FilteredUserAttributes, error)
	Login(ctx context.Context, email, password string) (*LoginOutput, error) 
}

type TaskService interface {
	Create(ctx context.Context, userId int, input CreateTaskInput) (Task, error)
	Get(ctx context.Context, userId, id int) (Task, error)
	List(ctx context.Context, userId, afterId, limit int) ([]Task, bool, error)
	Update(ctx context.Context, userId, id int, input UpdateTaskInput) (Task, error)
	Delete(ctx context.Context, userId, id int) error
}

