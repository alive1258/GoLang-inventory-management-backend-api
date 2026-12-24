// Application-level error types.
// Used to signal domain errors that map to HTTP status codes.

package errors

import "errors"

var (
	ErrNotFound          = errors.New("resource not found")
	ErrConflict          = errors.New("resource conflict")
	ErrInsufficientStock = errors.New("insufficient stock")
	ErrInvalidTransition = errors.New("invalid state transition")
	ErrUnauthorized      = errors.New("unauthorized")
	ErrForbidden         = errors.New("forbidden")
)

type AppError struct {
	Code    string
	Message string
	Details string
}

func (e *AppError) Error() string { return e.Message }

func New(code, message, details string) *AppError {
	return &AppError{Code: code, Message: message, Details: details}
}