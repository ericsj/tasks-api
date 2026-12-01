package service

import (
	"context"
	"errors"

	"github.com/ericsj/tasks-api/internal/domain"
	"github.com/ericsj/tasks-api/internal/httpapi"
	"github.com/ericsj/tasks-api/internal/service/service_deps"
)

type AuthService struct {
	userRepository service_deps.UserRepository
	tokenManager   service_deps.TokenManager
	cryptoHandler  service_deps.CryptoHandler
}

func NewAuthService(
	userRepository service_deps.UserRepository,
	tokenManager service_deps.TokenManager,
	cryptoHandler service_deps.CryptoHandler,
) *AuthService {
	return &AuthService{
		userRepository: userRepository,
		tokenManager:   tokenManager,
		cryptoHandler: cryptoHandler,
	}
}

func (s *AuthService) Register(ctx context.Context, email, password string) (*domain.FilteredUserAttributes, error) {
	_, err := s.userRepository.GetByEmail(ctx, email)
	if err != nil {
		// treat unexpected error
		if !errors.Is(err,httpapi.ErrNotFound) {
			return nil, err
			// treat user already exists condition
		} else {
			return nil, httpapi.ErrUserAlreadyExists
		}
	}
	password_hash, err := s.cryptoHandler.GenerateHashFromPassword(password)
	if err != nil {
		return nil, err
	}
	user, err := s.userRepository.Create(ctx, email, password_hash)
	if err != nil {
		return nil, err
	}
	return user, nil
}

func (s *AuthService) Login(ctx context.Context, email, password string) (*domain.LoginOutput, error) {
	user, err := s.userRepository.GetByEmail(ctx, email)
	if err != nil {
		return nil, err
	}
	err = s.cryptoHandler.CompareHashAndPassword(password, user.PasswordHash)
	if err != nil {
		return nil, err
	}
	token, err := s.tokenManager.Issue(user.Id)
	if err != nil {
		return nil, err
	}
	var filteredUserData = domain.FilteredUserAttributes{
		Id:    user.Id,
		Email: user.Email,
	}
	var tokenAndUserData = &domain.LoginOutput{
		Token: token,
		User:  filteredUserData,
	}
	return tokenAndUserData, nil
}
