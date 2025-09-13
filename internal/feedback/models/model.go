package models

import (
	"time"
)

type (
	FeedbackType   string
	FeedbackStatus string
)

const (
	Review   FeedbackType   = "review"
	Question FeedbackType   = "question"
	Problem  FeedbackType   = "problem"
	AtWork   FeedbackStatus = "work"
	Closed   FeedbackStatus = "closed"
)

type Feedback struct {
	ID        string         `json:"id"`
	Username  string         `json:"username"`
	Message   string         `json:"message"`
	Type      FeedbackType   `json:"type"`
	ChatID    int64          `json:"chat_id"`
	Status    FeedbackStatus `json:"status"`
	Answer    *string        `json:"answer"`
	CreatedAt time.Time      `json:"created_at"`
}

type FeedbackCreateParams struct {
	Username string         `json:"username"`
	Message  string         `json:"message"`
	Type     FeedbackType   `json:"type"`
	ChatID   int64          `json:"chat_id"`
	Status   FeedbackStatus `json:"status"`
}
