package handler

import (
	"context"
	"net/http"
	"slices"
	"testing"

	"miniserver/lab6/internal/auth"
	"miniserver/lab6/internal/service"
	"miniserver/lab6/internal/user"
)

// testStore retains the previous lab's in-memory storage for router tests.
type testStore struct {
	nextID  int
	records map[int]user.User
	hashes  map[int]string
}

func newTestHandler(t *testing.T) http.Handler {
	t.Helper()
	store := &testStore{records: make(map[int]user.User), hashes: make(map[int]string)}
	return New(service.NewUsers(store), newTestAuth(t, store))
}

func newTestAuth(t *testing.T, repo service.AuthRepository) *service.Auth {
	t.Helper()
	tokens, err := auth.NewTokens("local signing key exclusively for handler tests")
	if err != nil {
		t.Fatal(err)
	}
	return service.NewAuth(repo, tokens)
}

func (s *testStore) List(_ context.Context) ([]user.User, error) {
	records := make([]user.User, 0, len(s.records))
	for _, record := range s.records {
		records = append(records, record)
	}
	slices.SortFunc(records, func(a, b user.User) int { return a.ID - b.ID })
	return records, nil
}

func (s *testStore) Get(_ context.Context, id int) (user.User, error) {
	record, found := s.records[id]
	if !found {
		return user.User{}, user.ErrNotFound
	}
	return record, nil
}

func (s *testStore) Create(_ context.Context, name string, age int, hash string) (user.User, error) {
	s.nextID++
	record, err := s.save(s.nextID, name, age)
	if err == nil {
		s.hashes[record.ID] = hash
	}
	return record, err
}

func (s *testStore) Replace(_ context.Context, id int, name string, age int) (user.User, error) {
	if _, found := s.records[id]; !found {
		return user.User{}, user.ErrNotFound
	}
	return s.save(id, name, age)
}

func (s *testStore) Delete(_ context.Context, id int) error {
	if _, found := s.records[id]; !found {
		return user.ErrNotFound
	}
	delete(s.records, id)
	delete(s.hashes, id)
	return nil
}

func (s *testStore) Credentials(_ context.Context, name string) (user.Credentials, error) {
	for id, record := range s.records {
		if record.Name == name {
			return user.Credentials{UserID: id, PasswordHash: s.hashes[id]}, nil
		}
	}
	return user.Credentials{}, user.ErrNotFound
}

func (s *testStore) save(id int, name string, age int) (user.User, error) {
	for _, record := range s.records {
		if record.ID != id && record.Name == name {
			return user.User{}, user.ErrDuplicateName
		}
	}
	record := user.User{ID: id, Name: name, Age: age}
	s.records[id] = record
	return record, nil
}
