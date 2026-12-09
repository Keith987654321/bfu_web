package service

import (
	"context"
	"errors"
	"strings"
	"testing"

	"miniserver/lab7/internal/auth"
	"miniserver/lab7/internal/user"
)

type mockUserRepository struct {
	UserRepository
	create  func(context.Context, string, int, string) (user.User, error)
	replace func(context.Context, int, string, int) (user.User, error)
}

func (m mockUserRepository) Create(ctx context.Context, name string, age int, hash string) (user.User, error) {
	return m.create(ctx, name, age, hash)
}

func (m mockUserRepository) Replace(ctx context.Context, id int, name string, age int) (user.User, error) {
	return m.replace(ctx, id, name, age)
}

func TestCreateUser(t *testing.T) {
	maxName := strings.Repeat("ж", 127) + "a"
	const password = "lab-password"
	storageFailure := errors.New("storage unavailable")
	for _, tt := range []struct {
		label, name, savedName string
		age                    int
		repoError, wantError   error
	}{
		{label: "trimmed name", name: " Ada ", savedName: "Ada", age: 20},
		{label: "lower limits", name: "A", savedName: "A", age: 1},
		{label: "upper limits in bytes", name: maxName, savedName: maxName, age: 150},
		{label: "excess UTF-8 bytes", name: maxName + "b", age: 20, wantError: user.ErrInvalidName},
		{label: "blank name", name: " \t", age: 20, wantError: user.ErrInvalidName},
		{label: "NUL in name", name: "A\x00", age: 20, wantError: user.ErrInvalidName},
		{label: "age below minimum", name: "Ada", age: 0, wantError: user.ErrInvalidAge},
		{label: "age above maximum", name: "Ada", age: 151, wantError: user.ErrInvalidAge},
		{label: "duplicate", name: " Ada ", savedName: "Ada", age: 20, repoError: user.ErrDuplicateName, wantError: user.ErrDuplicateName},
		{label: "storage failure", name: "Ada", savedName: "Ada", age: 20, repoError: storageFailure, wantError: storageFailure},
	} {
		t.Run(tt.label, func(t *testing.T) {
			saved := user.User{ID: 1, Name: tt.savedName, Age: tt.age}
			calls := 0
			repo := mockUserRepository{
				create: func(ctx context.Context, name string, age int, hash string) (user.User, error) {
					calls++
					if ctx != t.Context() || name != tt.savedName || age != tt.age {
						t.Fatalf("unexpected repository call for %q, age %d", name, age)
					}
					if hash == password || (tt.label == "trimmed name" && auth.CheckPassword(password, hash) != nil) {
						t.Fatal("repository received an invalid password hash")
					}
					if tt.repoError != nil {
						return user.User{}, tt.repoError
					}
					return saved, nil
				},
			}
			record, err := NewUsers(repo).Create(t.Context(), user.Registration{
				Input: user.Input{Name: &tt.name, Age: &tt.age}, Password: password,
			})
			if !errors.Is(err, tt.wantError) {
				t.Fatalf("Create error = %v, want %v", err, tt.wantError)
			}
			wantCalls := 0
			if tt.savedName != "" {
				wantCalls = 1
			}
			if calls != wantCalls {
				t.Fatalf("repository calls = %d, want %d", calls, wantCalls)
			}
			if err == nil && record != saved {
				t.Fatalf("Create record = %+v, want %+v", record, saved)
			}
		})
	}
}

func TestReplaceUser(t *testing.T) {
	name, age := "  Grace  ", 42
	repo := mockUserRepository{
		replace: func(_ context.Context, id int, name string, age int) (user.User, error) {
			if id != 7 || name != "Grace" || age != 42 {
				t.Fatalf("unexpected replacement: %d %q %d", id, name, age)
			}
			return user.User{}, user.ErrNotFound
		},
	}
	svc := NewUsers(repo)
	for _, input := range []user.Input{{Name: &name}, {Age: &age}} {
		if _, err := svc.Replace(t.Context(), 7, input); !errors.Is(err, user.ErrIncomplete) {
			t.Fatalf("incomplete replacement error = %v", err)
		}
	}
	if _, err := svc.Replace(t.Context(), 7, user.Input{Name: &name, Age: &age}); !errors.Is(err, user.ErrNotFound) {
		t.Fatalf("missing user error = %v", err)
	}
}
