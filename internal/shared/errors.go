package shared

import "net/http"

// AppError represents an application error with HTTP status.
type AppError struct {
	Type    string `json:"error"`
	Message string `json:"detail"`
	Status  int    `json:"-"`
}

func (e *AppError) Error() string {
	return e.Message
}

// ErrorResponse represents an API error response.
// @Description Error response with type and detail
type ErrorResponse struct {
	Error  string `json:"error" example:"not_found"`
	Detail string `json:"detail" example:"Resource not found"`
}

// NewErrorResponse creates an ErrorResponse from an AppError.
func NewErrorResponse(err *AppError) ErrorResponse {
	return ErrorResponse{
		Error:  err.Type,
		Detail: err.Message,
	}
}

// ErrNotFound creates a not found error.
func ErrNotFound(message string) *AppError {
	return &AppError{Type: "not_found", Message: message, Status: http.StatusNotFound}
}

// ErrValidation creates a validation error.
func ErrValidation(message string) *AppError {
	return &AppError{Type: "validation_error", Message: message, Status: http.StatusUnprocessableEntity}
}

// ErrInternal creates an internal server error.
func ErrInternal(message string) *AppError {
	return &AppError{Type: "internal_error", Message: message, Status: http.StatusInternalServerError}
}

// ErrBadRequest creates a bad request error.
func ErrBadRequest(message string) *AppError {
	return &AppError{Type: "bad_request", Message: message, Status: http.StatusBadRequest}
}

// ErrUnauthorized creates an unauthorized error.
func ErrUnauthorized(message string) *AppError {
	return &AppError{Type: "unauthorized", Message: message, Status: http.StatusUnauthorized}
}

// ErrForbidden creates a forbidden error.
func ErrForbidden(message string) *AppError {
	return &AppError{Type: "forbidden", Message: message, Status: http.StatusForbidden}
}

// ErrConflict creates a conflict error.
func ErrConflict(message string) *AppError {
	return &AppError{Type: "conflict", Message: message, Status: http.StatusConflict}
}
