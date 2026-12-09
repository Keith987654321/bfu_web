package handler

import (
	"context"
	"net/http"
	"slices"

	"miniserver/lab5/internal/service"
	"miniserver/lab5/internal/user"
)

// testStore retains the previous lab's in-memory storage for router tests.
type testStore struct {
	nextID  int
	records map[int]user.User
}

func newTestHandler() http.Handler {
	return New(service.NewUsers(&testStore{records: make(map[int]user.User)}))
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

func (s *testStore) Create(_ context.Context, name string, age int) (user.User, error) {
	s.nextID++
	return s.save(s.nextID, name, age)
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
	return nil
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
