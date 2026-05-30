package handler

import (
	"encoding/json"
	"net/http"

	"mice/server/internal/service"
)

type UserHandler struct {
	svc service.UserService
}

func NewUserHandler(svc service.UserService) *UserHandler {
	return &UserHandler{svc: svc}
}

// GetPublicKeyByUsername manage the GET /users/{username}/public-key route
func (h *UserHandler) GetPublicKeyByUsername(w http.ResponseWriter, r *http.Request) {
	// Extract URL data
	username := r.URL.Query().Get("username") // Exemple: /key?username=john

	if username == "" {
		http.Error(w, "username parameter is required", http.StatusBadRequest)
		return
	}

	// Call user service
	key, err := h.svc.GetUserPublicKey(username)
	if err != nil {
		if err.Error() == "username cannot be empty" {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	// JSON response
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	// response encapsulation into a JSON object
	response := map[string]string{
		"username":   username,
		"public_key": key,
	}

	json.NewEncoder(w).Encode(response)
}
