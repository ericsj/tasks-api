package httpapi

import (
	"context"
	"errors"

	"github.com/ericsj/tasks-api/internal/domain"
)

type taskService interface {
	Create(ctx context.Context,input domain.CreateTaskInput) (domain.Task, error)
	Get(ctx context.Context, id int) (domain.Task, error)
	List(ctx context.Context, afterId, limit int) ([]domain.Task, bool, error)
	Update(ctx context.Context, id int, input domain.UpdateTaskInput) (domain.Task, error)
	Delete(ctx context.Context, id int) error
}

type ListResponseBody struct {
	Data []domain.Task `json:"data"`
	NextCursor *string `json:"nextCursor"`
}

var ErrUserAlreadyExists = errors.New("User already exists")
var ErrNotFound = errors.New("task not found")
var ErrInvalidInput = errors.New("invalid task input")
var ErrInvalidCredentialsInput = errors.New("make sure email/password are not empty and password length is between 12 and 72 bytes")