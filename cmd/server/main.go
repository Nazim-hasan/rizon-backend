package main

import (
	"log"
	"net/http"
	"os"

	"rizon-backend/internal/auth"
	"rizon-backend/internal/database"
	"rizon-backend/internal/feedback"
	"rizon-backend/internal/server"
	"rizon-backend/internal/slack"
)

func main() {
	// Initialize Database
	db, err := database.Initialize("./rizon.db")
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()
	log.Println("Database initialized successfully")

	// Initialize Services
	authService := auth.NewService(db)
	slackClient := slack.NewMockClient()
	feedbackService := feedback.NewService(db, slackClient)

	// Initialize Handlers
	authHandler := auth.NewHandler(authService)
	feedbackHandler := feedback.NewHandler(feedbackService)

	// Setup Router
	r := server.NewRouter(authHandler, feedbackHandler)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Server starting on port %s", port)
	if err := http.ListenAndServe(":"+port, r); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
