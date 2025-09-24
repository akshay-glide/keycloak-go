package handler

import "net/http"

func SecureHandler(w http.ResponseWriter, r *http.Request) {

	// 1. Retrieve the claims from the request context
	claims, ok := r.Context().Value("claims").(map[string]interface{})
	if !ok {
		http.Error(w, "Claims not found in context", http.StatusInternalServerError)
		return
	}

	// 2. Get the username from the claims
	username, ok := claims["preferred_username"].(string)
	if !ok {
		http.Error(w, "Username not found in claims", http.StatusInternalServerError)
		return
	}

	// 3. Respond with a welcome message
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("Welcome, " + username + "! You have accessed a secure endpoint."))
}
