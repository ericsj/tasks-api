package domain

import "errors"

type User struct {
	Id int 
	Email string
	PasswordHash string
}

type FilteredUserAttributes struct {
	Id int 
	Email string
}

type RegisterInput struct {
	Email string
	Password string
}

type LoginInput struct {
	Email string
	Password string
}

type LoginOutput struct {
	Token string
	User FilteredUserAttributes
}

var ErrUserAlreadyExists = errors.New("User already exists")
var ErrInvalidCredentialsInput = errors.New("make sure email/password are not empty and password length is between 12 and 72 bytes")
