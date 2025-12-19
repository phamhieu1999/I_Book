package apperr

import (
	"errors"
	"net/http"
)

type Code string

const (
	CodeNotFound         Code = "NOT_FOUND"
	CodeInvalidInput     Code = "INVALID_INPUT"
	CodeUnauthorized     Code = "UNAUTHORIZED"
	CodeConflict         Code = "CONFLICT"
	CodeInternal         Code = "INTERNAL"
	CodeTooManyRequests  Code = "TOO_MANY_REQUESTS"
	
	// User-friendly error messages
	ErrMsgInvalidInput    = "Invalid input provided"
	ErrMsgUnauthorized    = "Authentication required"
	ErrMsgForbidden       = "You don't have permission to perform this action"
	ErrMsgNotFound        = "Resource not found"
	ErrMsgConflict        = "Resource already exists or conflict occurred"
	ErrMsgInternal        = "An internal error occurred. Please try again later"
)

type AppError struct {
	Code    Code
	Message string
	Err     error
}

func (e *AppError) Error() string {
	if e.Err != nil {
		return e.Message + ": " + e.Err.Error()
	}
	return e.Message
}

func (e *AppError) Unwrap() error {
	return e.Err
}

func New(code Code, msg string) *AppError {
	return &AppError{
		Code:    code,
		Message: msg,
	}
}

func Wrap(code Code, msg string, err error) *AppError {
	return &AppError{
		Code:    code,
		Message: msg,
		Err:     err,
	}
}

func IsCode(err error, code Code) bool {
	var ae *AppError
	if errors.As(err, &ae) {
		return ae.Code == code
	}
	return false
}

func (e *AppError) HTTPStatus() int {
	switch e.Code {
	case CodeInvalidInput:
		return http.StatusBadRequest
	case CodeUnauthorized:
		return http.StatusUnauthorized
	case CodeNotFound:
		return http.StatusNotFound
	case CodeConflict:
		return http.StatusConflict
	case CodeTooManyRequests:
		return http.StatusTooManyRequests
	default:
		return http.StatusInternalServerError
	}
}

// UserMessage returns a user-friendly error message
func (e *AppError) UserMessage() string {
	if e.Message != "" {
		return e.Message
	}
	
	switch e.Code {
	case CodeInvalidInput:
		return ErrMsgInvalidInput
	case CodeUnauthorized:
		return ErrMsgUnauthorized
	case CodeNotFound:
		return ErrMsgNotFound
	case CodeConflict:
		return ErrMsgConflict
	default:
		return ErrMsgInternal
	}
}


