package user

import "errors"

type Registration struct {
	Input
	Password string `json:"password"`
}

type Login struct {
	Name     string `json:"name"`
	Password string `json:"password"`
}

type Credentials struct {
	UserID       int
	PasswordHash string
}

var (
	ErrInvalidPassword    = errors.New("password must be between 8 and 72 bytes")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrForbidden          = errors.New("forbidden")
)
