package auth

import (
	"errors"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

type Tokens struct {
	secret []byte
}

type claims struct {
	UserID int `json:"user_id"`
	jwt.RegisteredClaims
}

func NewTokens(secret string) (*Tokens, error) {
	if len(secret) < 32 {
		return nil, errors.New("JWT_SECRET must be at least 32 bytes")
	}
	return &Tokens{secret: []byte(secret)}, nil
}

func (t *Tokens) GenerateToken(userID int) (string, error) {
	now := time.Now()
	claims := claims{
		UserID: userID,
		RegisteredClaims: jwt.RegisteredClaims{
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(time.Hour)),
		},
	}
	return jwt.NewWithClaims(jwt.SigningMethodHS256, claims).SignedString(t.secret)
}

func (t *Tokens) ValidateToken(tokenString string) (int, error) {
	var data claims
	token, err := jwt.ParseWithClaims(tokenString, &data, func(*jwt.Token) (any, error) {
		return t.secret, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}), jwt.WithExpirationRequired(), jwt.WithIssuedAt())
	if err != nil {
		return 0, err
	}
	if !token.Valid || data.UserID <= 0 {
		return 0, errors.New("invalid token claims")
	}
	return data.UserID, nil
}
