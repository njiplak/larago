package repositories

import (
	"net/http"

	"go.laravel.com/validation"
	"go.laravel.com/web"
)

type InvalidQueryError struct {
	Message string
}

func (e InvalidQueryError) Error() string { return e.Message }

func (InvalidQueryError) StatusCode() int { return http.StatusBadRequest }

// UserMessageError is a refusal written for the user. It unwraps to a validation error on the "errors"
// key, so a browser goes back to the form with the message and a JSON client gets a 422; any other error
// stays a generic server error.
type UserMessageError struct {
	Message string
}

func (e UserMessageError) Error() string { return e.Message }

func (e UserMessageError) Unwrap() error {
	return &web.InputError{Fields: validation.Errors{{Field: "errors", Messages: []string{e.Message}}}}
}
