package service

import (
	"context"
	"errors"
	"strings"

	"miniserver/lab7/internal/auth"
	"miniserver/lab7/internal/user"
)

// bcrypt's standard cost keeps the work comparable for unknown users.
const dummyHash = "$2a$10$N9qo8uLOickgx2ZMRZoMyeIjZAgcfl7p92ldGxad68LJZdL17lhWy"

type AuthRepository interface {
	Get(context.Context, int) (user.User, error)
	Credentials(context.Context, string) (user.Credentials, error)
}

type Auth struct {
	repo   AuthRepository
	tokens *auth.Tokens
}

func NewAuth(repo AuthRepository, tokens *auth.Tokens) *Auth {
	return &Auth{repo: repo, tokens: tokens}
}

func (s *Auth) Login(ctx context.Context, input user.Login) (string, error) {
	if input.Name == "" || len(input.Name) > 255 || strings.ContainsRune(input.Name, 0) ||
		len(input.Password) < 8 || len(input.Password) > 72 {
		return "", user.ErrInvalidCredentials
	}
	credentials, err := s.repo.Credentials(ctx, input.Name)
	if errors.Is(err, user.ErrNotFound) || (err == nil && credentials.PasswordHash == "") {
		_ = auth.CheckPassword(input.Password, dummyHash)
		return "", user.ErrInvalidCredentials
	}
	if err != nil {
		return "", err
	}
	if err := auth.CheckPassword(input.Password, credentials.PasswordHash); err != nil {
		return "", user.ErrInvalidCredentials
	}
	return s.tokens.GenerateToken(credentials.UserID)
}

func (s *Auth) Authenticate(ctx context.Context, token string) (user.User, error) {
	id, err := s.tokens.ValidateToken(token)
	if err != nil {
		return user.User{}, user.ErrInvalidCredentials
	}
	record, err := s.repo.Get(ctx, id)
	if errors.Is(err, user.ErrNotFound) {
		return user.User{}, user.ErrInvalidCredentials
	}
	return record, err
}
