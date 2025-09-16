package handlers

import (
	"encoding/json"
	"net/http"

	"gmail-blocker/services"
)

type AuthHandler struct {
	gmailService *services.GmailService
}

func NewAuthHandler(gmailService *services.GmailService) *AuthHandler {
	return &AuthHandler{
		gmailService: gmailService,
	}
}

func (h *AuthHandler) GetAuthURL(w http.ResponseWriter, r *http.Request) {
	state := "random-state-string" // In production, use a secure random state
	url := h.gmailService.GetAuthURL(state)

	response := map[string]string{
		"url":   url,
		"state": state,
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (h *AuthHandler) HandleCallback(w http.ResponseWriter, r *http.Request) {
	var request struct {
		Code string `json:"code"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	user, err := h.gmailService.HandleCallback(request.Code)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}