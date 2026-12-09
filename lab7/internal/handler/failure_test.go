package handler

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"

	"miniserver/lab7/internal/service"
	"miniserver/lab7/internal/user"
)

type unavailableStore struct {
	service.UserRepository
}

func (unavailableStore) List(context.Context, user.ListOptions) ([]user.User, error) {
	return nil, errors.New("private database diagnostic")
}

func TestStorageFailure(t *testing.T) {
	api := New(service.NewUsers(unavailableStore{}), nil)
	response := request(api, "GET", "/users", "")
	checkJSONError(t, response, http.StatusInternalServerError)
	if !strings.Contains(response.Body.String(), "internal server error") || strings.Contains(response.Body.String(), "private database diagnostic") {
		t.Fatalf("unexpected internal error response: %s", response.Body)
	}
}
