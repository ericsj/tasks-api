package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/ericsj/tasks-api/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
)

type userRepositoryMock struct {
	mock.Mock
}

func (m *userRepositoryMock) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	args := m.Called(ctx, email)
	user, _ := args.Get(0).(*domain.User)
	return user, args.Error(1)
}
func (m *userRepositoryMock) Create(ctx context.Context, email, passwordHash string) (*domain.FilteredUserAttributes, error) {
	args := m.Called(ctx, email, passwordHash)
	user, _ := args.Get(0).(*domain.FilteredUserAttributes)
	return user, args.Error(1)
}

type cryptoHandlerMock struct {
	mock.Mock
}

func (m *cryptoHandlerMock) GenerateHashFromPassword(password string) (string, error) {
	args := m.Called(password)
	return args.String(0), args.Error(1)
}

func (m *cryptoHandlerMock) CompareHashAndPassword(password, hash string) error {
	args := m.Called(password, hash)
	return args.Error(0)
}

type tokenManagerMock struct {
	mock.Mock
}

func (m *tokenManagerMock) Issue(UserId int) (string, error) {
	args := m.Called(UserId)
	return args.String(0), args.Error(1)
}

func (m *tokenManagerMock) Parse(raw string) (int, error) {
	args := m.Called(raw)
	return args.Int(0), args.Error(1)
}

func getUserMock() (*domain.User, *domain.FilteredUserAttributes, string) {
	userMock := &domain.User{
		Id:    1,
		Email: "foo@bar.com",
	}
	filteredAttributesUserMock := &domain.FilteredUserAttributes{
		Id:    1,
		Email: "foo@bar.com",
	}
	password := "abcabcabcabc"
	return userMock, filteredAttributesUserMock, password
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
	passwordHash := "foo"
	userMock, filteredAttributesUserMock, password := getUserMock()
	userRepo.On("GetByEmail", ctx, userMock.Email).Return(nil, domain.ErrNotFound).Once()
	cryptoHandler.On("GenerateHashFromPassword", password).Return(passwordHash, nil).Once()
	userRepo.On("Create", ctx, userMock.Email, passwordHash).Return(filteredAttributesUserMock, nil).Once()
	got, err := authService.Register(ctx, userMock.Email, password)
	require.NoError(t, err)
	assert.Equal(t, filteredAttributesUserMock, got)
}

func TestRegisterTrimsSpace(t *testing.T) {
	ctx, authService, userRepo, cryptoHandler, _ := setupAuthTests(t)
	passwordHash := "foo"
	userMock, filteredAttributesUserMock, password := getUserMock()
	userMock.Email = "   foo@bar.com"
	userRepo.On("GetByEmail", ctx, filteredAttributesUserMock.Email).Return(nil, domain.ErrNotFound).Once()
	cryptoHandler.On("GenerateHashFromPassword", password).Return(passwordHash, nil).Once()
	userRepo.On("Create", ctx, filteredAttributesUserMock.Email, passwordHash).Return(filteredAttributesUserMock, nil).Once()
	got, err := authService.Register(ctx, userMock.Email, password)
	require.NoError(t, err)
	assert.Equal(t, filteredAttributesUserMock, got)
}

func TestRegisterReturnsErrorInvalidPasswords(t *testing.T) {
	testCases := []struct {
		name     string
		password string
	}{
		{
			name:     "empty password",
			password: "",
		},
		{
			name:     "too short password",
			password: "b",
		},
		{
			name:     "too long password",
			password: strings.Repeat("a", 73),
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			ctx, authService, userRepo, cryptoHandler, _ := setupAuthTests(t)
			email := "foo@bar.com"
			got, err := authService.Register(ctx, email, tc.password)
			require.ErrorIs(t, err, domain.ErrInvalidCredentialsInput)
			assert.Nil(t, got)
			userRepo.AssertNotCalled(t, "GetByEmail", mock.Anything, mock.Anything)
			cryptoHandler.AssertNotCalled(t, "GenerateHashFromPassword", mock.Anything)
			userRepo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything)
		})
	}
}

func TestRegisterReturnsErrorWhenEmailIsBeingUsed(t *testing.T) {
	ctx, authService, userRepo, cryptoHandler, _ := setupAuthTests(t)
	userMock, _, password := getUserMock()
	userRepo.On("GetByEmail", ctx, userMock.Email).Return(userMock, nil).Once()
	cryptoHandler.AssertNotCalled(t, "GenerateHashFromPassword", mock.Anything)
	userRepo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything)
	got, err := authService.Register(ctx, userMock.Email, password)
	assert.ErrorIs(t, err, domain.ErrUserAlreadyExists)
	assert.Nil(t, got)
}

func TestRegisterReturnsErrorWhenGetByEmailReturnsError(t *testing.T) {
	ctx, authService, userRepo, cryptoHandler, _ := setupAuthTests(t)
	userMock, _, password := getUserMock()
	errorMock := errors.New("")
	userRepo.On("GetByEmail", ctx, userMock.Email).Return(nil, errorMock).Once()
	cryptoHandler.AssertNotCalled(t, "GenerateHashFromPassword", mock.Anything)
	userRepo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything)
	got, err := authService.Register(ctx, userMock.Email, password)
	assert.ErrorIs(t, err, errorMock)
	assert.Nil(t, got)
}

func TestRegisterReturnsErrorWhenHashingFails(t *testing.T) {
	ctx, authService, userRepo, cryptoHandler, _ := setupAuthTests(t)
	userMock, _, password := getUserMock()
	errorMock := errors.New("")
	userRepo.On("GetByEmail", ctx, userMock.Email).Return(nil, domain.ErrNotFound).Once()
	cryptoHandler.On("GenerateHashFromPassword", password).Return("", errorMock).Once()
	userRepo.AssertNotCalled(t, "Create", mock.Anything, mock.Anything, mock.Anything)
	got, err := authService.Register(ctx, userMock.Email, password)
	assert.Equal(t, errorMock, err)
	assert.Nil(t, got)
}

func TestRegisterReturnsErrorWhenCreationFails(t *testing.T) {
	ctx, authService, userRepo, cryptoHandler, _ := setupAuthTests(t)
	passwordHash := "foo"
	errorMock := errors.New("")
	userMock, _, password := getUserMock()
	userRepo.On("GetByEmail", ctx, userMock.Email).Return(nil, domain.ErrNotFound).Once()
	cryptoHandler.On("GenerateHashFromPassword", password).Return(passwordHash, nil).Once()
	userRepo.On("Create", ctx, userMock.Email, passwordHash).Return(nil, errorMock).Once()
	got, err := authService.Register(ctx, userMock.Email, password)
	assert.Equal(t, errorMock, err)
	assert.Nil(t, got)
}

func TestLoginReturnsErrorWhenGetByEmailReturnsError(t *testing.T) {
	ctx, authService, userRepo, cryptoHandler, tokenManager := setupAuthTests(t)
	errorMock := errors.New("")
	userMock, _, password := getUserMock()
	userRepo.On("GetByEmail", ctx, userMock.Email).Return(nil, errorMock).Once()
	cryptoHandler.AssertNotCalled(t, "CompareHashAndPassword", mock.Anything, mock.Anything)
	tokenManager.AssertNotCalled(t, "Issue", mock.Anything)
	got, err := authService.Login(ctx, userMock.Email, password)
	assert.Equal(t, errorMock, err)
	assert.Nil(t, got)
}

func TestLoginReturnsErrorWhenCompareHashAndPasswordReturnsError(t *testing.T) {
	ctx, authService, userRepo, cryptoHandler, tokenManager := setupAuthTests(t)
	errorMock := errors.New("")
	passwordHash := "foo"
	userMock, _, password := getUserMock()
	userRepo.On("GetByEmail", ctx, userMock.Email).Return(nil, errorMock).Once()
	cryptoHandler.On("CompareHashAndPassword", password, passwordHash).Return(errorMock).Once()
	tokenManager.AssertNotCalled(t, "Issue", mock.Anything)
	got, err := authService.Login(ctx, userMock.Email, password)
	assert.Equal(t, errorMock, err)
	assert.Nil(t, got)
}

func TestLoginReturnsErrorWhenIssueReturnsError(t *testing.T) {
	ctx, authService, userRepo, cryptoHandler, tokenManager := setupAuthTests(t)
	errorMock := errors.New("")
	passwordHash := "foo"
	userMock, _, password := getUserMock()
	userRepo.On("GetByEmail", ctx, userMock.Email).Return(nil, errorMock).Once()
	cryptoHandler.On("CompareHashAndPassword", password, passwordHash).Return(errorMock).Once()
	tokenManager.On("Issue", userMock.Id).Return(nil, errorMock).Once()
	got, err := authService.Login(ctx, userMock.Email, password)
	assert.Equal(t, errorMock, err)
	assert.Nil(t, got)
}

func TestLoginSucces(t *testing.T) {
	ctx, authService, userRepo, cryptoHandler, tokenManager := setupAuthTests(t)
	passwordHash := "foo"
	tokenMock := "bar"
	userMock, filteredUserData, password := getUserMock()
	var tokenAndUserData = &domain.LoginOutput{
		Token: tokenMock,
		User:  *filteredUserData,
	}
	userMock.PasswordHash = passwordHash
	userRepo.On("GetByEmail", ctx, userMock.Email).Return(userMock, nil).Once()
	cryptoHandler.On("CompareHashAndPassword", password, passwordHash).Return(nil).Once()
	tokenManager.On("Issue", userMock.Id).Return(tokenMock, nil).Once()
	got, err := authService.Login(ctx, userMock.Email, password)
	require.NoError(t, err)
	assert.Equal(t, tokenAndUserData, got)
}
