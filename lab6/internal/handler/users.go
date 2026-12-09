package handler

import (
	"net/http"
	"strconv"

	"miniserver/lab6/internal/service"
	"miniserver/lab6/internal/user"

	"github.com/go-chi/chi/v5"
)

type usersAPI struct {
	users *service.Users
}

func (api usersAPI) list(w http.ResponseWriter, r *http.Request) {
	records, err := api.users.List(r.Context())
	if err != nil {
		writeFailure(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, records)
}

func (api usersAPI) get(w http.ResponseWriter, r *http.Request) {
	id, ok := readID(w, r)
	if !ok {
		return
	}
	record, err := api.users.Get(r.Context(), id)
	if err != nil {
		writeFailure(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, record)
}

func (api usersAPI) create(w http.ResponseWriter, r *http.Request) {
	input, ok := readJSON[user.Registration](w, r, "invalid user JSON")
	if !ok {
		return
	}
	record, err := api.users.Create(r.Context(), input)
	if err != nil {
		writeFailure(w, r, err)
		return
	}
	w.Header().Set("Location", "/users/"+strconv.Itoa(record.ID))
	writeJSON(w, http.StatusCreated, record)
}

func (api usersAPI) replace(w http.ResponseWriter, r *http.Request) {
	id, ok := readOwnerID(w, r)
	if !ok {
		return
	}
	input, ok := readJSON[user.Input](w, r, "invalid user JSON")
	if !ok {
		return
	}
	record, err := api.users.Replace(r.Context(), id, input)
	if err != nil {
		writeFailure(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, record)
}

func (api usersAPI) delete(w http.ResponseWriter, r *http.Request) {
	id, ok := readOwnerID(w, r)
	if !ok {
		return
	}
	if err := api.users.Delete(r.Context(), id); err != nil {
		writeFailure(w, r, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func readID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id < 1 {
		writeFailure(w, r, user.ErrInvalidID)
		return 0, false
	}
	return id, true
}
