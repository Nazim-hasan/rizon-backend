package auth

import (
	"crypto/rand"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"log"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
)

var (
	ErrInvalidToken = errors.New("invalid or expired token")
)

type Service struct {
	db *sql.DB
}

func NewService(db *sql.DB) *Service {
	return &Service{db: db}
}

// RequestLoginLink generates a token for the given email and "sends" it.
func (s *Service) RequestLoginLink(email string) error {
	// Check if user exists, if not create one
	var userID string
	err := s.db.QueryRow("SELECT id FROM users WHERE email = ?", email).Scan(&userID)
	if err == sql.ErrNoRows {
		userID = uuid.New().String()
		_, err = s.db.Exec("INSERT INTO users (id, email) VALUES (?, ?)", userID, email)
		if err != nil {
			return err
		}
	} else if err != nil {
		return err
	}

	// Generate Token
	tokenBytes := make([]byte, 32)
	if _, err := rand.Read(tokenBytes); err != nil {
		return err
	}
	token := hex.EncodeToString(tokenBytes)
	expiresAt := time.Now().Add(15 * time.Minute)

	_, err = s.db.Exec("INSERT INTO auth_tokens (token, user_id, expires_at) VALUES (?, ?, ?)", token, userID, expiresAt)
	if err != nil {
		return err
	}

	// Mock Send Email
	link := fmt.Sprintf("http://localhost:8080/auth/verify?token=%s", token)
	log.Printf("MOCK EMAIL TO %s: Login Link: %s", email, link)

	return nil
}

// VerifyLoginLink validates the token and returns the user.
func (s *Service) VerifyLoginLink(token string) (*User, error) {
	var authToken AuthToken
	var user User

	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Fetch token
	row := tx.QueryRow(`
		SELECT t.token, t.user_id, t.expires_at, t.used, u.id, u.email, u.created_at
		FROM auth_tokens t
		JOIN users u ON t.user_id = u.id
		WHERE t.token = ?
	`, token)

	err = row.Scan(&authToken.Token, &authToken.UserID, &authToken.ExpiresAt, &authToken.Used, &user.ID, &user.Email, &user.CreatedAt)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, ErrInvalidToken
		}
		return nil, err
	}

	if authToken.Used {
		return nil, errors.New("token already used")
	}

	if time.Now().After(authToken.ExpiresAt) {
		return nil, errors.New("token expired")
	}

	// Mark as used
	_, err = tx.Exec("UPDATE auth_tokens SET used = TRUE WHERE token = ?", token)
	if err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return &user, nil
}

func (s *Service) GenerateSessionToken(userID string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub": userID,
		"exp": time.Now().Add(24 * time.Hour).Unix(),
	})

	// TODO: Move secret to config/env
	return token.SignedString([]byte("secret"))
}
