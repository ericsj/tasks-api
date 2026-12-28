package auth

import (
	"encoding/base64"
	"strings"
	"testing"
	"testing/synctest"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var testSecret = []byte(strings.Repeat("s", 32))

func newTestTokenManager(t *testing.T) *TokenManager {
	t.Helper()
	manager, err := NewTokenManager(base64.StdEncoding.EncodeToString(testSecret))
	require.NoError(t, err)
	return manager
}

func TestNewTokenManagerReturnsErrorWhenSecretIsInvalid(t *testing.T) {
	tests := []struct{ name, secret, wantErr string }{
		{"not base64", "!", "failed to decode JWT secret"},
		{"shorter than 32 bytes", base64.StdEncoding.EncodeToString(testSecret[:31]), "at least 32 bytes"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			manager, err := NewTokenManager(tt.secret)

			assert.ErrorContains(t, err, tt.wantErr)
			assert.Nil(t, manager)
		})
	}
}

func TestIssuedTokenIsValidForUserUntil15Minutes(t *testing.T) {
	// synctest uses a fake clock, so the test does not really wait.
	synctest.Test(t, func(t *testing.T) {
		manager := newTestTokenManager(t)
		token, err := manager.Issue(7)
		require.NoError(t, err)

		time.Sleep(15*time.Minute - time.Second)
		userID, err := manager.Parse(token)
		require.NoError(t, err)
		assert.Equal(t, 7, userID)

		time.Sleep(time.Second)
		_, err = manager.Parse(token)
		assert.EqualError(t, err, "invalid token")
	})
}

func TestParseReturnsErrorWhenTokenIsInvalid(t *testing.T) {
	tests := []struct {
		name    string
		method  jwt.SigningMethod
		secret  []byte
		change  func(claims *jwt.RegisteredClaims)
		wantErr string
	}{
		{name: "different secret", secret: []byte(strings.Repeat("x", 32)), wantErr: "invalid token"},
		{name: "different signing method", method: jwt.SigningMethodHS512, wantErr: "invalid token"},
		{name: "different issuer", change: func(c *jwt.RegisteredClaims) { c.Issuer = "other" }, wantErr: "invalid token"},
		{name: "different audience", change: func(c *jwt.RegisteredClaims) { c.Audience = jwt.ClaimStrings{"other"} }, wantErr: "invalid token"},
		{name: "no expiration", change: func(c *jwt.RegisteredClaims) { c.ExpiresAt = nil }, wantErr: "invalid token"},
		{name: "issued in the future", change: func(c *jwt.RegisteredClaims) { c.IssuedAt = jwt.NewNumericDate(time.Now().Add(time.Minute)) }, wantErr: "invalid token"},
		{name: "non-numeric subject", change: func(c *jwt.RegisteredClaims) { c.Subject = "abc" }, wantErr: "invalid subject"},
		{name: "zero subject", change: func(c *jwt.RegisteredClaims) { c.Subject = "0" }, wantErr: "invalid subject"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Starts from a valid token and changes only what the case describes.
			claims := jwt.RegisteredClaims{
				Subject:   "7",
				Issuer:    "tasks-api",
				Audience:  jwt.ClaimStrings{"tasks-api"},
				ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
			}
			if tt.change != nil {
				tt.change(&claims)
			}
			method, secret := tt.method, tt.secret
			if method == nil {
				method = jwt.SigningMethodHS256
			}
			if secret == nil {
				secret = testSecret
			}
			token, err := jwt.NewWithClaims(method, claims).SignedString(secret)
			require.NoError(t, err)

			userID, err := newTestTokenManager(t).Parse(token)

			assert.EqualError(t, err, tt.wantErr)
			assert.Zero(t, userID)
		})
	}
}
