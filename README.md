# keycloak-go
This is demo repo where we connect with Keycloak server and authenticates the request

### Steps Involved:
# Intercepts the request.
# Extracts the bearer token.
# Validates the token using Keycloak's OIDC config and JWKS (not hardcoded keys).
# Proceeds if valid, blocks if not.