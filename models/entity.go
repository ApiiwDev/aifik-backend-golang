package models

import "time"

type AIConfig struct {
	ID        int       `json:"id"`
	APIKey    string    `json:"api_key"`
	Model     string    `json:"model"`
	IsActive  bool      `json:"is_active"`
	Email     *string   `json:"email"`
	UpdatedAt time.Time `json:"updated_at"`
}

type KnowledgeBase struct {
	ID          int       `json:"id"`
	Topic       string    `json:"topic"`
	Keyword     string    `json:"keyword"`
	Description string    `json:"description"`
	Tags        *string   `json:"tags"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}
