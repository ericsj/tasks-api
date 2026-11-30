package auth

import (
	"github.com/ericsj/tasks-api/internal/service/service_deps"
	"golang.org/x/crypto/bcrypt"
)

type BcryptAdapter struct {}
func NewBrcyptAdapter () *BcryptAdapter { return &BcryptAdapter{} }

func(*BcryptAdapter) GenerateHashFromPassword (password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password),bcrypt.DefaultCost)
	if err != nil { return "", err }
	return string(hash), nil
}

func (*BcryptAdapter) CompareHashAndPassword (password, hash string) error {
	return bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
}


var _ service_deps.CryptoHandler = (*BcryptAdapter)(nil)