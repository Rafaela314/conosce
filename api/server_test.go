package api

import (
	"testing"
)

func TestNewServer(t *testing.T) {
	server := NewServer()
	if server == nil {
		t.Error("Expected server to be created, got nil")
	}

	if server.router == nil {
		t.Error("Expected router to be initialized, got nil")
	}
}

func TestErrorResponse(t *testing.T) {
	err := &testError{"test error"}
	response := errorResponse(err)

	if response["error"] != err.Error() {
		t.Errorf("Expected error message '%s', got '%s'", err.Error(), response["error"])
	}
}

type testError struct {
	message string
}

func (e *testError) Error() string {
	return e.message
}
