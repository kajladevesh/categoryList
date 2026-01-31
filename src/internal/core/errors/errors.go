package errors

import (
	"errors"
	"net/http"
)

var (
	ErrUserAlreadyExists = errors.New("user already exists")
	ErrUserNotFound      = errors.New("user not found")
	ErrInternalServer    = errors.New("internal server error")
	ErrInvalidUsername   = errors.New("invalid username")
	ErrInvalidPassword   = errors.New("invalid password")
	ErrMissingUsername   = errors.New("missing username")
	ErrMissingPassword   = errors.New("missing password")
)

func MapAndWriteError(w http.ResponseWriter, err error) {
	switch err {
	case ErrUserAlreadyExists:
		http.Error(w, err.Error(), http.StatusConflict) // 409 Conflict
	case ErrUserNotFound, ErrMissingUsername, ErrMissingPassword:
		http.Error(w, err.Error(), http.StatusBadRequest) // 400 Bad Request
	case ErrInternalServer:
		http.Error(w, err.Error(), http.StatusInternalServerError) // 500
	default:
		http.Error(w, "unexpected error", http.StatusInternalServerError)
	}
}
