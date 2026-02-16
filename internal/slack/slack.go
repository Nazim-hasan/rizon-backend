package slack

import (
	"log"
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
