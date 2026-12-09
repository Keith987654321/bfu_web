package main

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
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
		http.Error(w, "user not found", http.StatusNotFound)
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
	_, found := api.users[id]
	if found {
		api.users[id] = record
	}
	api.mu.Unlock()

	if !found {
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}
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
		http.Error(w, "user not found", http.StatusNotFound)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func readID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id < 1 {
		http.Error(w, "user id must be positive", http.StatusBadRequest)
		return 0, false
	}
	return id, true
}

func readUser(w http.ResponseWriter, r *http.Request) (userInput, bool) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		http.Error(w, "expected application/json", http.StatusUnsupportedMediaType)
		return userInput{}, false
	}

	decoder := json.NewDecoder(r.Body)
	var input userInput
	if err := decoder.Decode(&input); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return userInput{}, false
	}
	var extra json.RawMessage
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		http.Error(w, "expected one JSON object", http.StatusBadRequest)
		return userInput{}, false
	}
	if input.Name == nil || input.Age == nil {
		http.Error(w, "name and age are required", http.StatusBadRequest)
		return userInput{}, false
	}
	return input, true
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(value)
}
