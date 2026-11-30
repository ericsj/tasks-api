package httpapi_deps

import (
	"context"

	"github.com/ericsj/tasks-api/internal/domain"
)

type AuthService interface {
	Register(ctx context.Context, email, password string) (*domain.FilteredUserAttributes, error)
	Login(ctx context.Context, email, password string) (*domain.LoginOutput, error) 
}