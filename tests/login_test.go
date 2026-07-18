package tests

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/yourusername/JWTAuthenticationService/handlers"
	"github.com/yourusername/JWTAuthenticationService/models"
)

func TestLoginHandler(t *testing.T) {
	// Create a new HTTP request
	req, err := http.NewRequest("POST", "/login", nil)
	if err != nil {
		t.Fatal(err)
	}

	// Create a new HTTP response recorder
	w := httptest.NewRecorder()

	// Call the login handler
	handlers.LoginHandler(w, req)

	// Check the response status code
	if w.Code != http.StatusOK {
		t.Errorf("Expected status code %d, got %d", http.StatusOK, w.Code)
	}
}