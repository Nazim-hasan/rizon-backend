package auth

import (
	"encoding/json"
	"net/http"
)

type ValidationHandler struct {
	service *Service
}

func NewHandler(service *Service) *ValidationHandler {
	return &ValidationHandler{service: service}
}

func (h *ValidationHandler) RequestLoginLink(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Email string `json:"email"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if req.Email == "" {
		http.Error(w, "Email is required", http.StatusBadRequest)
		return
	}

	if err := h.service.RequestLoginLink(req.Email); err != nil {
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{"message": "Login link sent (check server logs)"})
}

func (h *ValidationHandler) VerifyLoginLink(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	if token == "" {
		http.Error(w, "Token is required", http.StatusBadRequest)
		return
	}

	user, err := h.service.VerifyLoginLink(token)
	if err != nil {
		if err == ErrInvalidToken {
			http.Error(w, "Invalid or expired token", http.StatusUnauthorized)
			return
		}
		http.Error(w, "Internal server error", http.StatusInternalServerError)
		return
	}

	sessionToken, err := h.service.GenerateSessionToken(user.ID)
	if err != nil {
		http.Error(w, "Failed to generate session", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"token": sessionToken,
		"user":  user,
	})
}

// EmailLoginRedirect handles the HTTP link from email and redirects to the deep link
func (h *ValidationHandler) EmailLoginRedirect(w http.ResponseWriter, r *http.Request) {
	token := r.URL.Query().Get("token")
	if token == "" {
		http.Error(w, "Token is required", http.StatusBadRequest)
		return
	}

	deepLink := "rizon://auth/verify?token=" + token
	http.Redirect(w, r, deepLink, http.StatusFound)
}
