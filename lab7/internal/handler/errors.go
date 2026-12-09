package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"miniserver/lab7/internal/user"

	"github.com/go-chi/chi/v5"
	chimiddleware "github.com/go-chi/chi/v5/middleware"
)

type errorResponse struct {
	Message string `json:"error"`
}

func writeFailure(w http.ResponseWriter, r *http.Request, err error) {
	for _, response := range []struct {
		err    error
		status int
	}{
		{user.ErrInvalidID, http.StatusBadRequest},
		{user.ErrIncomplete, http.StatusBadRequest},
		{user.ErrInvalidName, http.StatusBadRequest},
		{user.ErrInvalidAge, http.StatusBadRequest},
		{user.ErrListOptions, http.StatusBadRequest},
		{user.ErrEmptyPatch, http.StatusBadRequest},
		{user.ErrInvalidPassword, http.StatusBadRequest},
		{user.ErrInvalidCredentials, http.StatusUnauthorized},
		{user.ErrForbidden, http.StatusForbidden},
		{user.ErrDuplicateName, http.StatusConflict},
		{user.ErrNotFound, http.StatusNotFound},
	} {
		if errors.Is(err, response.err) {
			if response.status == http.StatusUnauthorized {
				w.Header().Set("WWW-Authenticate", "Bearer")
			}
			writeError(w, response.status, response.err.Error())
			return
		}
	}
	slog.ErrorContext(r.Context(), "operation failed", "method", r.Method, "path", r.URL.Path,
		"error_type", fmt.Sprintf("%T", err))
	writeError(w, http.StatusInternalServerError, "internal server error")
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, errorResponse{Message: message})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(value); err != nil {
		slog.Error("write JSON response", "status", status, "error_type", fmt.Sprintf("%T", err))
	}
}

func logErrors(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		response := chimiddleware.NewWrapResponseWriter(w, r.ProtoMajor)
		defer func() {
			if failure := recover(); failure != nil {
				if failure == http.ErrAbortHandler {
					panic(failure)
				}
				slog.ErrorContext(r.Context(), "request panic", "method", r.Method, "path", r.URL.Path,
					"status", http.StatusInternalServerError, "panic_type", fmt.Sprintf("%T", failure))
				if response.Status() != 0 {
					panic(http.ErrAbortHandler)
				}
				writeError(response, http.StatusInternalServerError, "internal server error")
				return
			}
			if status := response.Status(); status >= 400 {
				level := slog.LevelWarn
				if status >= 500 {
					level = slog.LevelError
				}
				slog.Log(r.Context(), level, "request failed", "method", r.Method, "path", r.URL.Path, "status", status)
			}
		}()
		next.ServeHTTP(response, r)
	})
}

func methodNotAllowed(router chi.Routes, w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	if r.URL.RawPath != "" {
		path = r.URL.RawPath
	}
	var methods []string
	for _, method := range []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete} {
		if router.Match(chi.NewRouteContext(), method, path) {
			methods = append(methods, method)
		}
	}
	w.Header().Set("Allow", strings.Join(methods, ", "))
	writeError(w, http.StatusMethodNotAllowed, "method not allowed")
}
