package handler

import (
	"context"
	"net/http"
	"strings"

	"miniserver/lab8/internal/service"
	"miniserver/lab8/internal/user"
)

type authAPI struct {
	auth *service.Auth
}

type accountKey struct{}

func (api authAPI) login(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	input, ok := readJSON[user.Login](w, r, "invalid login JSON")
	if !ok {
		return
	}
	token, err := api.auth.Login(r.Context(), input)
	if err != nil {
		writeFailure(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, struct {
		Token string `json:"token"`
	}{Token: token})
}

func (api authAPI) require(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		fields := strings.Fields(r.Header.Get("Authorization"))
		if len(fields) != 2 || !strings.EqualFold(fields[0], "Bearer") {
			writeFailure(w, r, user.ErrInvalidCredentials)
			return
		}
		record, err := api.auth.Authenticate(r.Context(), fields[1])
		if err != nil {
			writeFailure(w, r, err)
			return
		}
		ctx := context.WithValue(r.Context(), accountKey{}, record)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func (api authAPI) me(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, account(r))
}

func account(r *http.Request) user.User {
	record, _ := r.Context().Value(accountKey{}).(user.User)
	return record
}

func requireOwner(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		id, ok := readID(w, r)
		if !ok {
			return
		}
		if account(r).ID != id {
			writeFailure(w, r, user.ErrForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}
