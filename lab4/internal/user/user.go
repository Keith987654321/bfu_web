package user

import "errors"

type User struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

type Input struct {
	Name *string `json:"name"`
	Age  *int    `json:"age"`
}

var (
	ErrInvalidID     = errors.New("user id must be positive")
	ErrIncomplete    = errors.New("name and age are required")
	ErrInvalidName   = errors.New("name must be 1 to 255 bytes and cannot contain NUL")
	ErrInvalidAge    = errors.New("age must be between 1 and 150")
	ErrDuplicateName = errors.New("name is already in use")
	ErrNotFound      = errors.New("user not found")
)
