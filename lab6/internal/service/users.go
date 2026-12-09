package service

import (
	"context"
	"strings"

	"miniserver/lab6/internal/auth"
	"miniserver/lab6/internal/user"
)

type UserRepository interface {
	List(context.Context) ([]user.User, error)
	Get(context.Context, int) (user.User, error)
	Create(ctx context.Context, name string, age int, passwordHash string) (user.User, error)
	Replace(context.Context, int, string, int) (user.User, error)
	Delete(context.Context, int) error
}

type Users struct {
	repo UserRepository
}

func NewUsers(repo UserRepository) *Users {
	return &Users{repo: repo}
}

func (s *Users) List(ctx context.Context) ([]user.User, error) {
	return s.repo.List(ctx)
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

func validate(input user.Input) (string, int, error) {
	if input.Name == nil || input.Age == nil {
		return "", 0, user.ErrIncomplete
	}
	name := strings.TrimSpace(*input.Name)
	if name == "" || len(name) > 255 || strings.ContainsRune(name, 0) {
		return "", 0, user.ErrInvalidName
	}
	if *input.Age < 1 || *input.Age > 150 {
		return "", 0, user.ErrInvalidAge
	}
	return name, *input.Age, nil
}
