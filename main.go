package main

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/dgrijalva/jwt-go"
	"github.com/yourusername/JWTAuthenticationService/config"
	"github.com/yourusername/JWTAuthenticationService/handlers"
	"github.com/yourusername/JWTAuthenticationService/models"
)

func main() {
	// Load configuration
	cfg, err := config.LoadConfig()
	if err != nil {
		log.Fatal(err)
	}

	// Create a new JWT token
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"iss": "yourusername",
		"exp": time.Now().Add(time.Hour * 72).Unix(),
	})

	// Sign the token with the secret key
	tokenString, err := token.SignedString([]byte(cfg.SecretKey))
	if err != nil {
		log.Fatal(err)
	}

	// Create a new HTTP server
	http.HandleFunc("/login", handlers.LoginHandler)
	http.HandleFunc("/protected", handlers.ProtectedHandler)

	// Start the server
	fmt.Printf("Server listening on port %d\n", cfg.Port)
	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", cfg.Port), nil))
// rewrote this part
}