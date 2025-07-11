package models

import (
	"time"
)

type FeedbackType string

const (
	Review   FeedbackType = "review"
	Question FeedbackType = "question"
	Problem  FeedbackType = "problem"
)

type Feedback struct {
	ID        string       `json:"id"`
	Username  string       `json:"username"`
	Message   string       `json:"message"`
	Type      FeedbackType `json:"type"`
	CreatedAt time.Time    `json:"created_at"`
}

type FeedbackCreateParams struct {
	Username string       `json:"username"`
	Message  string       `json:"message"`
	Type     FeedbackType `json:"type"`
}
