package service

import (
	"context"
	"strings"

	"miniserver/lab8/internal/auth"
	"miniserver/lab8/internal/user"
)

type UserRepository interface {
	List(context.Context, user.ListOptions) ([]user.User, error)
	Get(context.Context, int) (user.User, error)
	Create(ctx context.Context, name string, age int, passwordHash string) (user.User, error)
	Replace(context.Context, int, string, int) (user.User, error)
	Patch(context.Context, int, user.Input) (user.User, error)
	Delete(context.Context, int) error
}

type Users struct {
	repo UserRepository
}

func NewUsers(repo UserRepository) *Users {
	return &Users{repo: repo}
}

func (s *Users) List(ctx context.Context, options user.ListOptions) ([]user.User, error) {
	return s.repo.List(ctx, options)
}

func (s *Users) Get(ctx context.Context, id int) (user.User, error) {
	return s.repo.Get(ctx, id)
}

func (s *Users) Create(ctx context.Context, input user.Registration) (user.User, error) {
	name, age, err := validate(input.Input)
	if err != nil {
		return user.User{}, err
	}
	hash, err := auth.HashPassword(input.Password)
	if err != nil {
		return user.User{}, err
	}
	return s.repo.Create(ctx, name, age, hash)
}

func (s *Users) Replace(ctx context.Context, id int, input user.Input) (user.User, error) {
	name, age, err := validate(input)
	if err != nil {
		return user.User{}, err
	}
	return s.repo.Replace(ctx, id, name, age)
}

func (s *Users) Delete(ctx context.Context, id int) error {
	return s.repo.Delete(ctx, id)
}

func (s *Users) Patch(ctx context.Context, id int, input user.Input) (user.User, error) {
	if input.Name == nil && input.Age == nil {
		return user.User{}, user.ErrEmptyPatch
	}
	normalized, err := normalize(input)
	if err != nil {
		return user.User{}, err
	}
	return s.repo.Patch(ctx, id, normalized)
}

func validate(input user.Input) (string, int, error) {
	if input.Name == nil || input.Age == nil {
		return "", 0, user.ErrIncomplete
	}
	normalized, err := normalize(input)
	if err != nil {
		return "", 0, err
	}
	return *normalized.Name, *normalized.Age, nil
}

func normalize(input user.Input) (user.Input, error) {
	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" || len(name) > 255 || strings.ContainsRune(name, 0) {
			return user.Input{}, user.ErrInvalidName
		}
		input.Name = &name
	}
	if input.Age != nil && (*input.Age < 1 || *input.Age > 150) {
		return user.Input{}, user.ErrInvalidAge
	}
	return input, nil
}
