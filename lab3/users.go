package main

import (
	"net/http"
	"slices"
	"strconv"
	"sync"

	"github.com/go-chi/chi/v5"
)

type user struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
	Age  int    `json:"age"`
}

type userInput struct {
	Name *string `json:"name"`
	Age  *int    `json:"age"`
}

type usersAPI struct {
	mu     sync.RWMutex
	nextID int
	users  map[int]user
}

func registerUsers(router chi.Router) {
	api := &usersAPI{users: make(map[int]user)}
	router.Get("/users", api.list)
	router.Post("/users", api.create)
	router.Get("/users/{id}", api.get)
	router.Put("/users/{id}", api.replace)
	router.Delete("/users/{id}", api.delete)
}

func (api *usersAPI) list(w http.ResponseWriter, _ *http.Request) {
	api.mu.RLock()
	users := make([]user, 0, len(api.users))
	for _, record := range api.users {
		users = append(users, record)
	}
	api.mu.RUnlock()

	slices.SortFunc(users, func(a, b user) int {
		return a.ID - b.ID
	})
	writeJSON(w, http.StatusOK, users)
}

func (api *usersAPI) get(w http.ResponseWriter, r *http.Request) {
	id, ok := readID(w, r)
	if !ok {
		return
	}
	api.mu.RLock()
	record, found := api.users[id]
	api.mu.RUnlock()
	if !found {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	writeJSON(w, http.StatusOK, record)
}

func (api *usersAPI) create(w http.ResponseWriter, r *http.Request) {
	input, ok := readUser(w, r)
	if !ok {
		return
	}
	api.mu.Lock()
	if api.nameInUse(*input.Name, 0) {
		api.mu.Unlock()
		writeError(w, http.StatusConflict, "name is already in use")
		return
	}
	api.nextID++
	record := user{ID: api.nextID, Name: *input.Name, Age: *input.Age}
	api.users[record.ID] = record
	api.mu.Unlock()

	w.Header().Set("Location", "/users/"+strconv.Itoa(record.ID))
	writeJSON(w, http.StatusCreated, record)
}

func (api *usersAPI) replace(w http.ResponseWriter, r *http.Request) {
	id, ok := readID(w, r)
	if !ok {
		return
	}
	input, ok := readUser(w, r)
	if !ok {
		return
	}
	record := user{ID: id, Name: *input.Name, Age: *input.Age}

	api.mu.Lock()
	if _, found := api.users[id]; !found {
		api.mu.Unlock()
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	if api.nameInUse(record.Name, id) {
		api.mu.Unlock()
		writeError(w, http.StatusConflict, "name is already in use")
		return
	}
	api.users[id] = record
	api.mu.Unlock()

	writeJSON(w, http.StatusOK, record)
}

func (api *usersAPI) delete(w http.ResponseWriter, r *http.Request) {
	id, ok := readID(w, r)
	if !ok {
		return
	}
	api.mu.Lock()
	_, found := api.users[id]
	delete(api.users, id)
	api.mu.Unlock()

	if !found {
		writeError(w, http.StatusNotFound, "user not found")
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func readID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id < 1 {
		writeError(w, http.StatusBadRequest, "user id must be positive")
		return 0, false
	}
	return id, true
}

// Caller holds the lock so checking and saving a name are atomic.
func (api *usersAPI) nameInUse(name string, exceptID int) bool {
	for id, record := range api.users {
		if id != exceptID && record.Name == name {
			return true
		}
	}
	return false
}
