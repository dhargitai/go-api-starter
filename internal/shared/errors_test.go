package shared

import (
	"net/http"
	"testing"
)

func TestAppError_Error(t *testing.T) {
	err := &AppError{Type: "test_error", Message: "test message", Status: 400}
	if err.Error() != "test message" {
		t.Errorf("Error() = %q, want %q", err.Error(), "test message")
	}
}

func TestErrNotFound(t *testing.T) {
	err := ErrNotFound("item not found")
	if err.Type != "not_found" {
		t.Errorf("Type = %q, want %q", err.Type, "not_found")
	}
	if err.Message != "item not found" {
		t.Errorf("Message = %q, want %q", err.Message, "item not found")
	}
	if err.Status != http.StatusNotFound {
		t.Errorf("Status = %d, want %d", err.Status, http.StatusNotFound)
	}
}

func TestErrValidation(t *testing.T) {
	err := ErrValidation("invalid input")
	if err.Type != "validation_error" {
		t.Errorf("Type = %q, want %q", err.Type, "validation_error")
	}
	if err.Status != http.StatusUnprocessableEntity {
		t.Errorf("Status = %d, want %d", err.Status, http.StatusUnprocessableEntity)
	}
}

func TestErrInternal(t *testing.T) {
	err := ErrInternal("server error")
	if err.Type != "internal_error" {
		t.Errorf("Type = %q, want %q", err.Type, "internal_error")
	}
	if err.Status != http.StatusInternalServerError {
		t.Errorf("Status = %d, want %d", err.Status, http.StatusInternalServerError)
	}
}

func TestErrBadRequest(t *testing.T) {
	err := ErrBadRequest("bad request")
	if err.Type != "bad_request" {
		t.Errorf("Type = %q, want %q", err.Type, "bad_request")
	}
	if err.Status != http.StatusBadRequest {
		t.Errorf("Status = %d, want %d", err.Status, http.StatusBadRequest)
	}
}

func TestErrUnauthorized(t *testing.T) {
	err := ErrUnauthorized("unauthorized")
	if err.Type != "unauthorized" {
		t.Errorf("Type = %q, want %q", err.Type, "unauthorized")
	}
	if err.Status != http.StatusUnauthorized {
		t.Errorf("Status = %d, want %d", err.Status, http.StatusUnauthorized)
	}
}

func TestErrForbidden(t *testing.T) {
	err := ErrForbidden("forbidden")
	if err.Type != "forbidden" {
		t.Errorf("Type = %q, want %q", err.Type, "forbidden")
	}
	if err.Status != http.StatusForbidden {
		t.Errorf("Status = %d, want %d", err.Status, http.StatusForbidden)
	}
}

func TestErrConflict(t *testing.T) {
	err := ErrConflict("conflict")
	if err.Type != "conflict" {
		t.Errorf("Type = %q, want %q", err.Type, "conflict")
	}
	if err.Status != http.StatusConflict {
		t.Errorf("Status = %d, want %d", err.Status, http.StatusConflict)
	}
}

func TestNewErrorResponse(t *testing.T) {
	appErr := &AppError{Type: "test_error", Message: "test message", Status: 400}
	resp := NewErrorResponse(appErr)

	if resp.Error != "test_error" {
		t.Errorf("Error = %q, want %q", resp.Error, "test_error")
	}
	if resp.Detail != "test message" {
		t.Errorf("Detail = %q, want %q", resp.Detail, "test message")
	}
}
