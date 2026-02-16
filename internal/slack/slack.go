package slack

import (
	"bytes"
	"encoding/json"
	"errors"
	"log"
	"net/http"
	"time"
)

type Client interface {
	Publish(message string) error
}

type MockClient struct{}

func NewMockClient() *MockClient {
	return &MockClient{}
}

func (c *MockClient) Publish(message string) error {
	log.Printf("[SLACK MOCK] Publish: %s", message)
	return nil
}

type WebhookClient struct {
	WebhookURL string
	client     *http.Client
}

func NewWebhookClient(webhookURL string) *WebhookClient {
	return &WebhookClient{
		WebhookURL: webhookURL,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *WebhookClient) Publish(message string) error {
	payload := map[string]string{
		"text": message,
	}
	data, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	resp, err := c.client.Post(c.WebhookURL, "application/json", bytes.NewBuffer(data))
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		return errors.New("failed to send to slack: " + resp.Status)
	}

	return nil
}
