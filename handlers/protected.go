package handlers

import (
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/yourusername/JWTAuthenticationService/config"
	"github.com/yourusername/JWTAuthenticationService/models"
	"github.com/dgrijalva/jwt-go"
)

func ProtectedHandler(w http.ResponseWriter, r *http.Request) {
	// Load the configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Get the JWT token from the request header
	tokenString := r.Header.Get("Authorization")

	// Parse the JWT token
	token, err := jwt.ParseWithClaims(tokenString, jwt.MapClaims{}, func(token *jwt.Token) (interface{}, error) {
		return []byte(cfg.SecretKey), nil
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusUnauthorized)
		return
	}

	// Check if the token is valid
	if !token.Valid {
		http.Error(w, "Invalid token", http.StatusUnauthorized)
		return
	}

	// Return a protected resource
	w.Write([]byte("Hello, world!"))
}