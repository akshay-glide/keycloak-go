package auth

import (
	"context"
	"log"

	"github.com/coreos/go-oidc/v3/oidc"
)

const (
	issuerURL = "http://localhost:8080/realms/demo-realm"
	clientID  = "demo-client"
)

func InitOIDCVerifier() (*oidc.IDTokenVerifier, error) {

	ctx := context.Background()
	log.Printf("Initializing OIDC Verifier with issuer URL: %s and client ID: %s", issuerURL, clientID)

	provider, err := oidc.NewProvider(ctx, issuerURL)
	if err != nil {
		log.Printf("Failed to initialize OIDC provider: %v", err)
		return nil, err
	}

	config := &oidc.Config{
		ClientID: clientID,
	}

	verifier := provider.Verifier(config)
	log.Println("OIDC Verifier initialized successfully")
	return verifier, nil
}
