package server

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"rizon-backend/internal/auth"
	"rizon-backend/internal/feedback"
)

func NewRouter(authHandler *auth.ValidationHandler, feedbackHandler *feedback.Handler) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	r.Post("/auth/login", authHandler.RequestLoginLink)

	r.Get("/auth/verify", authHandler.VerifyLoginLink)
	r.Get("/auth/email-login", authHandler.EmailLoginRedirect)

	r.Group(func(r chi.Router) {
		r.Use(AuthMiddleware)
		r.Post("/feedback", feedbackHandler.SubmitFeedback)
	})

	return r
}
