package main

import (
	"log"
	"net/http"
	"os"

	"github.com/joho/godotenv"

	"rizon-backend/internal/auth"
	"rizon-backend/internal/database"
	"rizon-backend/internal/email"
	"rizon-backend/internal/feedback"
	"rizon-backend/internal/server"
	"rizon-backend/internal/slack"
)

func main() {
	// Load .env file
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, relying on environment variables")
	}

	// Initialize Database
	db, err := database.Initialize("./rizon.db")
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()
	log.Println("Database initialized successfully")

	// Initialize Email Service
	smtpHost := os.Getenv("SMTP_HOST")
	smtpPort := os.Getenv("SMTP_PORT")
	smtpUser := os.Getenv("SMTP_USER")
	smtpPass := os.Getenv("SMTP_PASS")
	smtpFrom := os.Getenv("SMTP_FROM")

	if smtpHost == "" || smtpPort == "" || smtpUser == "" || smtpPass == "" || smtpFrom == "" {
		log.Println("Warning: SMTP configuration is missing. Email sending will fail.")
	}

	emailSender := email.NewSMTPSender(smtpHost, smtpPort, smtpUser, smtpPass, smtpFrom)

	// Initialize Slack Client
	slackWebhookURL := os.Getenv("SLACK_WEBHOOK_URL")
	var slackClient slack.Client
	if slackWebhookURL != "" {
		slackClient = slack.NewWebhookClient(slackWebhookURL)
		log.Println("Slack integration enabled")
	} else {
		slackClient = slack.NewMockClient()
		log.Println("Slack integration disabled (mock mode)")
	}

	// Initialize Services
	authService := auth.NewService(db, emailSender)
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
