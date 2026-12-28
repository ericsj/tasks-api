package httpapi

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/ericsj/tasks-api/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type mockAuthService struct {
	mock.Mock
}

var _ domain.AuthService = (*mockAuthService)(nil)

func (m *mockAuthService) Register(ctx context.Context, email, password string) (*domain.FilteredUserAttributes, error) {
	args := m.Called(ctx, email, password)
	user, _ := args.Get(0).(*domain.FilteredUserAttributes)
	return user, args.Error(1)
}

func (m *mockAuthService) Login(ctx context.Context, email, password string) (*domain.LoginOutput, error) {
	args := m.Called(ctx, email, password)
	output, _ := args.Get(0).(*domain.LoginOutput)
	return output, args.Error(1)
}

func TestAuthHandler(t *testing.T) {
	const (
		email     = "foo@bar.com"
		password  = "abcabcabcabc"
		validBody = `{"email":"foo@bar.com","password":"abcabcabcabc"}`
	)
	type ctxKey struct{}
	ctx := context.WithValue(context.Background(), ctxKey{}, "marker")
	user := domain.FilteredUserAttributes{Id: 1, Email: email}

	tests := []struct {
		name          string
		path          string
		body          string
		serviceMethod string // empty when the service must not be called
		serviceResult any
		serviceErr    error
		wantStatus    int
		wantBody      string
	}{
		{
			name:          "register returns 201 with created user",
			path:          "/register",
			body:          validBody,
			serviceMethod: "Register",
			serviceResult: &user,
			wantStatus:    http.StatusCreated,
			wantBody:      `{"Id":1,"Email":"foo@bar.com"}`,
		},
		{
			name:       "register returns 400 when body is invalid JSON",
			path:       "/register",
			body:       `{`,
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"error":"invalid JSON"}`,
		},
		{
			name:          "register returns 409 when user already exists",
			path:          "/register",
			body:          validBody,
			serviceMethod: "Register",
			serviceErr:    domain.ErrUserAlreadyExists,
			wantStatus:    http.StatusConflict,
			wantBody:      `{"error":"user already exists"}`,
		},
		{
			name:          "login returns 200 with token and user",
			path:          "/login",
			body:          validBody,
			serviceMethod: "Login",
			serviceResult: &domain.LoginOutput{Token: "token", User: user},
			wantStatus:    http.StatusOK,
			wantBody:      `{"Token":"token","User":{"Id":1,"Email":"foo@bar.com"}}`,
		},
		{
			name:       "login returns 400 when body is invalid JSON",
			path:       "/login",
			body:       `{`,
			wantStatus: http.StatusBadRequest,
			wantBody:   `{"error":"invalid JSON"}`,
		},
		{
			name:          "login returns 404 when user is not found",
			path:          "/login",
			body:          validBody,
			serviceMethod: "Login",
			serviceErr:    domain.ErrNotFound,
			wantStatus:    http.StatusNotFound,
			wantBody:      `{"error":"not found"}`,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			svc := &mockAuthService{}
			svc.Test(t)
			t.Cleanup(func() { svc.AssertExpectations(t) })
			req := httptest.NewRequest(http.MethodPost, tt.path, strings.NewReader(tt.body)).WithContext(ctx)
			if tt.serviceMethod != "" {
				svc.On(tt.serviceMethod, ctx, email, password).
					Return(tt.serviceResult, tt.serviceErr).Once()
			}
			mux := http.NewServeMux()
			NewAuthHandler(svc).Register(mux)
			rec := httptest.NewRecorder()

			mux.ServeHTTP(rec, req)

			assert.Equal(t, tt.wantStatus, rec.Code)
			assert.JSONEq(t, tt.wantBody, rec.Body.String())
		})
	}
}
