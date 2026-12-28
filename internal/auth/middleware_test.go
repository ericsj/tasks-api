package auth

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUserIDFromContextReturnsStoredUserId(t *testing.T) {
	userID, ok := UserIDFromContext(ContextWithUserId(context.Background(), 7))

	assert.True(t, ok)
	assert.Equal(t, 7, userID)
}

func TestUserIDFromContextReturnsFalseWhenUserIsMissing(t *testing.T) {
	_, ok := UserIDFromContext(context.Background())

	assert.False(t, ok)
}

func TestRequireAuthCallsNextWithUserIdWhenTokenIsValid(t *testing.T) {
	manager := newTestTokenManager(t)
	token, err := manager.Issue(7)
	require.NoError(t, err)

	for _, scheme := range []string{"Bearer", "bearer"} {
		t.Run(scheme, func(t *testing.T) {
			var gotUserID int
			next := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				gotUserID, _ = UserIDFromContext(r.Context())
				w.WriteHeader(http.StatusNoContent)
			})
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Header.Set("Authorization", scheme+" "+token)
			rec := httptest.NewRecorder()

			manager.RequireAuth(next).ServeHTTP(rec, req)

			assert.Equal(t, http.StatusNoContent, rec.Code)
			assert.Equal(t, 7, gotUserID)
		})
	}
}

func TestRequireAuthReturnsUnauthorizedWithoutCallingNextWhenHeaderIsInvalid(t *testing.T) {
	manager := newTestTokenManager(t)
	token, err := manager.Issue(7)
	require.NoError(t, err)

	tests := []struct{ name, header string }{
		{"missing header", ""},
		{"missing token", "Bearer"},
		{"different scheme", "Basic " + token},
		{"extra content", "Bearer " + token + " extra"},
		{"invalid token", "Bearer invalid"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			next := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
				t.Error("next handler must not be called")
			})
			req := httptest.NewRequest(http.MethodGet, "/", nil)
			req.Header.Set("Authorization", tt.header)
			rec := httptest.NewRecorder()

			manager.RequireAuth(next).ServeHTTP(rec, req)

			assert.Equal(t, http.StatusUnauthorized, rec.Code)
		})
	}
}
