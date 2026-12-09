package handler

import (
	"net/http"
	"net/url"
	"strconv"

	"miniserver/lab7/internal/service"
	"miniserver/lab7/internal/user"

	"github.com/go-chi/chi/v5"
)

type usersAPI struct {
	users *service.Users
}

func (api usersAPI) list(w http.ResponseWriter, r *http.Request) {
	options, err := readListOptions(r.URL.RawQuery)
	if err != nil {
		writeFailure(w, r, err)
		return
	}
	records, err := api.users.List(r.Context(), options)
	if err != nil {
		writeFailure(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, records)
}

func readListOptions(rawQuery string) (user.ListOptions, error) {
	query, err := url.ParseQuery(rawQuery)
	if err != nil {
		return user.ListOptions{}, user.ErrListOptions
	}
	var options user.ListOptions
	if ages, ok := query["min_age"]; ok {
		age, err := strconv.Atoi(ages[0])
		if len(ages) != 1 || err != nil || age < 1 || age > 150 {
			return user.ListOptions{}, user.ErrListOptions
		}
		options.MinAge = age
	}
	if values, ok := query["include_event_count"]; ok {
		if len(values) != 1 || (values[0] != "true" && values[0] != "false") {
			return user.ListOptions{}, user.ErrListOptions
		}
		options.IncludeEventCount = values[0] == "true"
	}
	return options, nil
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

func (api usersAPI) patch(w http.ResponseWriter, r *http.Request) {
	id, ok := readOwnerID(w, r)
	if !ok {
		return
	}
	input, ok := readJSON[user.Input](w, r, "invalid user JSON")
	if !ok {
		return
	}
	record, err := api.users.Patch(r.Context(), id, input)
	if err != nil {
		writeFailure(w, r, err)
		return
	}
	writeJSON(w, http.StatusOK, record)
}

func readID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(chi.URLParam(r, "id"))
	if err != nil || id < 1 {
		writeFailure(w, r, user.ErrInvalidID)
		return 0, false
	}
	return id, true
}
