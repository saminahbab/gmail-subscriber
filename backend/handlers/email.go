package handlers

import (
	"encoding/json"
	"net/http"

	"gmail-blocker/models"
	"gmail-blocker/services"
)

type EmailHandler struct {
	gmailService   *services.GmailService
	clusterService *services.ClusterService
}

func NewEmailHandler(gmailService *services.GmailService, clusterService *services.ClusterService) *EmailHandler {
	return &EmailHandler{
		gmailService:   gmailService,
		clusterService: clusterService,
	}
}

func (h *EmailHandler) FetchEmails(w http.ResponseWriter, r *http.Request) {
	var request struct {
		UserEmail string `json:"userEmail"`
		Days      int    `json:"days"`
	}

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	if request.Days <= 0 {
		request.Days = 7 // Default to 7 days
	}

	// Extract JWT token from Authorization header
	authHeader := r.Header.Get("Authorization")
	if authHeader == "" {
		http.Error(w, "Authorization header required", http.StatusUnauthorized)
		return
	}

	// Remove "Bearer " prefix
	accessToken := authHeader
	if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
		accessToken = authHeader[7:]
	}

	emails, err := h.gmailService.FetchEmailsWithToken(accessToken, request.UserEmail, request.Days)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Cluster the emails
	clusters := h.clusterService.ClusterEmails(emails)

	response := map[string]interface{}{
		"emails":   emails,
		"clusters": clusters,
		"count":    len(emails),
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func (h *EmailHandler) GetClusters(w http.ResponseWriter, r *http.Request) {
	clusters := h.clusterService.GetClusters()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(clusters)
}

func (h *EmailHandler) BulkUnsubscribe(w http.ResponseWriter, r *http.Request) {
	var request models.UnsubscribeRequest

	if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		return
	}

	result := models.UnsubscribeResult{
		Success: []string{},
		Failed:  []string{},
		Errors:  make(map[string]string),
	}

	for _, clusterID := range request.ClusterIDs {
		cluster, exists := h.clusterService.GetCluster(clusterID)
		if !exists {
			result.Failed = append(result.Failed, clusterID)
			result.Errors[clusterID] = "Cluster not found"
			continue
		}

		if !cluster.CanUnsubscribe {
			result.Failed = append(result.Failed, clusterID)
			result.Errors[clusterID] = "No unsubscribe links found"
			continue
		}

		err := h.gmailService.Unsubscribe(cluster.UnsubscribeLinks)
		if err != nil {
			result.Failed = append(result.Failed, clusterID)
			result.Errors[clusterID] = err.Error()
		} else {
			result.Success = append(result.Success, clusterID)
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}