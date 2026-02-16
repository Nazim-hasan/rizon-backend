package feedback

import (
	"database/sql"
	"errors"

	"github.com/google/uuid"

	"rizon-backend/internal/slack"
)

type Service struct {
	db          *sql.DB
	slackClient slack.Client
}

func NewService(db *sql.DB, slackClient slack.Client) *Service {
	return &Service{
		db:          db,
		slackClient: slackClient,
	}
}

func (s *Service) SubmitFeedback(userID, content string) error {
	// Check for duplicates (same content from same user within 5 mins)
	var count int
	err := s.db.QueryRow(`
		SELECT COUNT(*) FROM feedback 
		WHERE user_id = ? AND content = ? AND created_at > datetime('now', '-5 minutes')
	`, userID, content).Scan(&count)

	if err != nil {
		return err
	}
	if count > 0 {
		return errors.New("duplicate feedback submission")
	}

	// Insert into DB
	id := uuid.New().String()
	_, err = s.db.Exec("INSERT INTO feedback (id, user_id, content) VALUES (?, ?, ?)", id, userID, content)
	if err != nil {
		return err
	}

	// Publish to Slack (async to not block response, or sync is fine for this scale)
	// User req: "not interrupted by UI transitions" - fast return is good.
	// We'll do it synchronously for simplicity unless it's slow. Mock is fast.
	go func() {
		_ = s.slackClient.Publish("New Feedback from " + userID + ": " + content)
	}()

	return nil
}
