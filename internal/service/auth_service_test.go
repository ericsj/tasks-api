package service

import (
	"context"
	"testing"

	"github.com/ericsj/tasks-api/internal/domain"
	"github.com/stretchr/testify/mock"
)

type userRepositoryMock struct {
	mock.Mock
}

func (m *userRepositoryMock) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	_ = m.Called(ctx, email)
	return &domain.User{
		Id: 232,
	}, nil
}
func (m *userRepositoryMock) Create(ctx context.Context, email, passwordHash string) (*domain.FilteredUserAttributes, error) {
	_ = m.Called(ctx, email, passwordHash)
	return &domain.FilteredUserAttributes{
		Id: 123,
	}, nil
}

type cryptoHandlerMock struct {
	mock.Mock
}

func (m *cryptoHandlerMock) GenerateHashFromPassword(password string) (string, error) {
	m.Called(password)
	return "foo", nil
}

func (m *cryptoHandlerMock) CompareHashAndPassword(password, hash string) error {
	m.Called(password, hash)
	return nil
}

type tokenManagerMock struct {
	mock.Mock
}

func (m *tokenManagerMock) Issue(UserId int) (string, error) {
	m.Called(UserId)
	return "foo", nil
}

func (m *tokenManagerMock) Parse(raw string) (int, error) {
	m.Called(raw)
	return 1, nil
}

func setupAuthTests(t *testing.T) (context.Context, *AuthService, *userRepositoryMock, *cryptoHandlerMock, *tokenManagerMock) {
	t.Helper()
	userRepo := userRepositoryMock{}
	userRepo.Test(t)
	cryptoHandler := cryptoHandlerMock{}
	tokenManager := tokenManagerMock{}
	t.Cleanup(func() { userRepo.AssertExpectations(t) })
	ctx := context.WithValue(context.Background(), "test", "marker")
	return ctx, NewAuthService(&userRepo, &tokenManager, &cryptoHandler), &userRepo, &cryptoHandler, &tokenManager
}

func TestRegisterSuccess(t *testing.T) {
	ctx, authService, userRepo, cryptoHandler, _ := setupAuthTests(t)
	email := "foo@bar.com"
	password := "abcabcabc"
	passwordHash := "efg"
	userMock := domain.User{
		Email: email,
	}
	userRepo.On("GetByEmail", ctx, email).Return(nil, domain.ErrNotFound)
	userRepo.On("Create", ctx, email, passwordHash).Return(userMock, nil)
	cryptoHandler.On("GenerateHashFromPassword", password).Return(passwordHash, nil)
	authService.Register(ctx, email, password)
}
