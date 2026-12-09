package handler

import (
	_ "embed"
	"fmt"
	"net/http"

	"miniserver/lab5/internal/service"

	"github.com/go-chi/chi/v5"
)

//go:embed openapi.json
var apiSpec []byte

func New(users *service.Users) http.Handler {
	router := chi.NewRouter()
	router.Use(logErrors)
	router.NotFound(func(w http.ResponseWriter, _ *http.Request) {
		writeError(w, http.StatusNotFound, "route not found")
	})
	router.MethodNotAllowed(func(w http.ResponseWriter, r *http.Request) {
		methodNotAllowed(router, w, r)
	})
	router.Get("/", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintln(w, "Main Page")
	})
	router.Get("/openapi.json", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Write(apiSpec)
	})

	api := usersAPI{users: users}
	router.Get("/users", api.list)
	router.Post("/users", api.create)
	router.Get("/users/{id}", api.get)
	router.Put("/users/{id}", api.replace)
	router.Delete("/users/{id}", api.delete)
	return router
}
