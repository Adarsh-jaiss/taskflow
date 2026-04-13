package utils

import "net/http"

type HTTPError struct {
	Status int
	Err    *APIError
}

func (e *HTTPError) Error() string {
	if e.Err != nil {
		return e.Err.Message
	}
	return "unknown error"
}

func NewUnauthorizedError(message string) *HTTPError {
	return &HTTPError{
		Status: http.StatusUnauthorized,
		Err: &APIError{
			Code:    "UNAUTHORIZED",
			Message: message,
		},
	}
}

func NewBadRequestError(message string) *HTTPError {
	return &HTTPError{
		Status: http.StatusBadRequest,
		Err: &APIError{
			Code:    "BAD_REQUEST",
			Message: message,
		},
	}
}

func NewInternalServerError() *HTTPError {
	return &HTTPError{
		Status: http.StatusInternalServerError,
		Err: &APIError{
			Code:    "INTERNAL_SERVER_ERROR",
			Message: "Something went wrong",
		},
	}
}


func NotFoundError(message string) *HTTPError {
	return &HTTPError{
		Status: http.StatusNotFound,
		Err: &APIError{
			Code:    "NOT_FOUND",
			Message: message,
		},
	}
}
