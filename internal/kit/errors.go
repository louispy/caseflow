package kit

import (
	"errors"
	"fmt"
	"net/http"
)

// Error is an error the API can show to a client. Handlers return one of
// the constructors below instead of writing HTTP status codes themselves.
type Error struct {
	Status  int    `json:"-"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

// NotFound reports that a resource does not exist.
func NotFound(resource string) *Error {
	return &Error{Status: http.StatusNotFound, Code: "not_found", Message: resource + " not found"}
}

// Invalid reports a bad input field.
func Invalid(field, reason string) *Error {
	return &Error{Status: http.StatusBadRequest, Code: "invalid", Message: fmt.Sprintf("%s: %s", field, reason)}
}

// Conflict reports that the request clashes with the current state.
func Conflict(message string) *Error {
	return &Error{Status: http.StatusConflict, Code: "conflict", Message: message}
}

// asAPIError turns any error into an *Error. Unknown errors become a
// generic 500 so internal details never reach the client.
func asAPIError(err error) *Error {
	var e *Error
	if errors.As(err, &e) {
		return e
	}
	return &Error{Status: http.StatusInternalServerError, Code: "internal", Message: "internal error"}
}
