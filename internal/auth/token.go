package auth

import (
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"time"

	"github.com/ericsj/tasks-api/internal/service/service_deps"
	"github.com/golang-jwt/jwt/v5"
)

type Claims struct {jwt.RegisteredClaims}
type TokenManager struct {
	secret []byte
}

func NewTokenManager(encodedSecret string) (*TokenManager, error) {
	secret, err := base64.StdEncoding.DecodeString(encodedSecret)
	if err != nil { return nil, fmt.Errorf("failed to decode JWT secret: %w", err)}
	if len(secret) < 32  { return nil, fmt.Errorf("JWT secret must be at least 32 bytes")}
	return &TokenManager{secret: secret}, nil
}

func (m *TokenManager) Issue(UserId int) (string, error) {
	now := time.Now()
	claims := Claims{
		jwt.RegisteredClaims{
				Subject: strconv.Itoa(UserId),
				Issuer: "tasks-api",
				Audience: jwt.ClaimStrings{"tasks-api"},
				IssuedAt: jwt.NewNumericDate(now),
				ExpiresAt: jwt.NewNumericDate(now.Add(15 * time.Minute)),
			},
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256,claims)
	return token.SignedString(m.secret)
}

func (m *TokenManager) Parse(raw string) (int, error) {
	claims := &Claims{}
	token, err := jwt.ParseWithClaims(
		raw,
		claims, 
		func(token *jwt.Token) (any, error) {
			if token.Method != jwt.SigningMethodHS256 {
				return nil, fmt.Errorf("Invalid token signing method: %v", token.Method)
			}
			return m.secret, nil
		},
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer("tasks-api"),
		jwt.WithAudience("tasks-api"),
		jwt.WithExpirationRequired(),
		jwt.WithIssuedAt(),
	)
	if err != nil || token == nil || !token.Valid {
		return 0, errors.New("invalid token")
	}
	id, err := strconv.Atoi(claims.Subject)
	if err != nil || id <= 0 { return 0, errors.New("invalid subject") }
	return id, nil
}

var _ service_deps.TokenManager = (*TokenManager)(nil)