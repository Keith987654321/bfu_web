package user

import "errors"

type User struct {
	ID         int    `json:"id"`
	Name       string `json:"name"`
	Age        int    `json:"age"`
	EventCount *int64 `json:"event_count,omitempty"`
}

type ListOptions struct {
	MinAge            int
	IncludeEventCount bool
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
	ErrListOptions   = errors.New("min_age must be between 1 and 150 and include_event_count must be true or false")
	ErrEmptyPatch    = errors.New("name or age is required")
	ErrDuplicateName = errors.New("name is already in use")
	ErrNotFound      = errors.New("user not found")
)
