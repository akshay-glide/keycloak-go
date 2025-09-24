package main

import (
	"keycloak-go/auth"
	"keycloak-go/handler"
	"log"
	"net/http"
)

func main() {

	// 1. Initialize a OIDC Verfier used to verify the token from keycloak
	verifier, err := auth.InitOIDCVerifier()
	if err != nil {
		log.Fatalf("Failed to initialize OIDC Verifier: %v", err)
	}

	// 2. Set up the HTTP server and routes
	mux := http.NewServeMux()
	mux.Handle("/secure", auth.AuthMiddleware(verifier)(http.HandlerFunc(handler.SecureHandler)))

	log.Println("Starting server on :8081")
	if err := http.ListenAndServe(":8081", mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
