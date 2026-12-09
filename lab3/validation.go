package main

import (
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"strings"
)

const maxBodyBytes = 1 << 20

func readUser(w http.ResponseWriter, r *http.Request) (userInput, bool) {
	mediaType, _, err := mime.ParseMediaType(r.Header.Get("Content-Type"))
	if err != nil || mediaType != "application/json" {
		writeError(w, http.StatusUnsupportedMediaType, "expected application/json")
		return userInput{}, false
	}

	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, maxBodyBytes))
	decoder.DisallowUnknownFields()
	var input userInput
	if err := decoder.Decode(&input); err != nil {
		writeDecodeError(w, err, "invalid user JSON")
		return userInput{}, false
	}
	var extra json.RawMessage
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		writeDecodeError(w, err, "expected one JSON object")
		return userInput{}, false
	}
	if input.Name == nil || input.Age == nil {
		writeError(w, http.StatusBadRequest, "name and age are required")
		return userInput{}, false
	}

	name := strings.TrimSpace(*input.Name)
	if name == "" || len(name) > 255 || strings.ContainsRune(name, 0) {
		writeError(w, http.StatusBadRequest, "name must be 1 to 255 bytes and cannot contain NUL")
		return userInput{}, false
	}
	if *input.Age < 1 || *input.Age > 150 {
		writeError(w, http.StatusBadRequest, "age must be between 1 and 150")
		return userInput{}, false
	}
	input.Name = &name
	return input, true
}

func writeDecodeError(w http.ResponseWriter, err error, message string) {
	var tooLarge *http.MaxBytesError
	if errors.As(err, &tooLarge) {
		writeError(w, http.StatusRequestEntityTooLarge, "request body exceeds 1 MiB")
		return
	}
	writeError(w, http.StatusBadRequest, message)
}
