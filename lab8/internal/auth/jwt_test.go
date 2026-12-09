package auth

import (
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
)

func TestValidateToken_ValidToken(t *testing.T) {
	tokens := testTokens(t)
	userID := 42

	token, err := tokens.GenerateToken(userID)
	if err != nil {
		t.Fatalf("can't generate token: %v", err)
	}

	id, err := tokens.ValidateToken(token)
	if err != nil {
		t.Fatalf("invalid token: %v", err)
	}

	if id != userID {
		t.Errorf("expected user id %d, got %d", userID, id)
	}
}

func TestValidateToken_InvalidSignature(t *testing.T) {
	tokens := testTokens(t)
	now := time.Now()
	claims := jwt.MapClaims{
		"user_id": 42,
		"iat":     now.Unix(),
		"exp":     now.Add(time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signedToken, err := token.SignedString([]byte("invalid-secret-key"))
	if err != nil {
		t.Fatalf("can't sign token: %v", err)
	}

	_, err = tokens.ValidateToken(signedToken)

	if err == nil {
		t.Error("failed to validate invalid token")
	}
}

func testTokens(t *testing.T) *Tokens {
	t.Helper()
	tokens, err := NewTokens("a signing key for these test cases only")
	if err != nil {
		t.Fatal(err)
	}
	return tokens
}

func TestValidateToken_InvalidClaims(t *testing.T) {
	tokens := testTokens(t)
	now := time.Now()
	for _, tc := range []struct {
		name       string
		id         any
		expiration any
	}{
		{"expired", 42, now.Add(-time.Hour).Unix()},
		{"missing expiration", 42, nil},
		{"nonpositive ID", 0, now.Add(time.Hour).Unix()},
		{"non-integer ID", 42.5, now.Add(time.Hour).Unix()},
		{"overflow ID", uint64(1) << 63, now.Add(time.Hour).Unix()},
	} {
		t.Run(tc.name, func(t *testing.T) {
			token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
				"user_id": tc.id, "iat": now.Unix(), "exp": tc.expiration,
			})
			signed, err := token.SignedString(tokens.secret)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := tokens.ValidateToken(signed); err == nil {
				t.Fatal("invalid claims accepted")
			}
		})
	}
}
