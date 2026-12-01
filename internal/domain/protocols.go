package domain

import (
	"context"
)

type AuthService interface {
	Register(ctx context.Context, email, password string) (*FilteredUserAttributes, error)
	Login(ctx context.Context, email, password string) (*LoginOutput, error) 
}

type TaskService interface {
	Create(ctx context.Context,input CreateTaskInput) (Task, error)
	Get(ctx context.Context, id int) (Task, error)
	List(ctx context.Context, afterId, limit int) ([]Task, bool, error)
	Update(ctx context.Context, id int, input UpdateTaskInput) (Task, error)
	Delete(ctx context.Context, id int) error
}

