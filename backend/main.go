package main

import (
	"fmt"
	"log"
	"net/http"
	"os"

	"gmail-blocker/handlers"
	"gmail-blocker/services"

	gorillaHandlers "github.com/gorilla/handlers"
	"github.com/gorilla/mux"
)

func main() {
	// Initialize services
	gmailService := services.NewGmailService()
	clusterService := services.NewClusterService()

	// Initialize handlers
	authHandler := handlers.NewAuthHandler(gmailService)
	emailHandler := handlers.NewEmailHandler(gmailService, clusterService)

	// Setup routes
	r := mux.NewRouter()

	// Auth routes
	r.HandleFunc("/auth/url", authHandler.GetAuthURL).Methods("GET")
	r.HandleFunc("/auth/callback", authHandler.HandleCallback).Methods("POST")

	// Email routes
	r.HandleFunc("/emails/fetch", emailHandler.FetchEmails).Methods("POST")
	r.HandleFunc("/clusters", emailHandler.GetClusters).Methods("GET")
	r.HandleFunc("/unsubscribe", emailHandler.BulkUnsubscribe).Methods("POST")

	// CORS middleware
	corsHandler := gorillaHandlers.CORS(
		gorillaHandlers.AllowedOrigins([]string{"http://localhost:3000", "http://127.0.0.1:3000"}),
		gorillaHandlers.AllowedMethods([]string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}),
		gorillaHandlers.AllowedHeaders([]string{"X-Requested-With", "Content-Type", "Authorization", "Accept", "Origin"}),
		gorillaHandlers.AllowCredentials(),
	)(r)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Printf("Server starting on port %s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, corsHandler))
}