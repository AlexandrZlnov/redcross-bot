package domain

import (
	"time"

	"github.com/google/uuid"
)

// Block - MenuBlock represents a menu item in the system
type Block struct {
	ID           uuid.UUID  `json:"id"`
	Title        *string    `json:"title"`
	Description  *string    `json:"description"`
	Content      *string    `json:"content"`
	ParentID     *uuid.UUID `json:"parent_id,omitempty"`
	Tags         []string   `json:"tags"`
	IsSearchable bool       `json:"is_searchable"`
	CreatedAt    time.Time  `json:"createdAt"`
	UpdatedAt    time.Time  `json:"updatedAt"`
}

// BlockCreate MenuBlockCreate represents the data needed to create a new menu block
type BlockCreate struct {
	Title        string     `json:"title" validate:"required"`
	Content      string     `json:"content,omitempty"`
	Description  string     `json:"description,omitempty"`
	ParentID     *uuid.UUID `json:"parent_id,omitempty"`
	Tags         []string   `json:"tags,omitempty"`
	IsSearchable bool       `json:"is_searchable,omitempty"`
}

// BlockUpdate MenuBlockUpdate represents the data needed to update a menu block
type BlockUpdate struct {
	Title        string     `json:"title,omitempty"`
	Description  string     `json:"description,omitempty"`
	Content      string     `json:"content,omitempty"`
	ParentID     *uuid.UUID `json:"parent_id,omitempty"`
	Tags         []string   `json:"tags,omitempty"`
	IsSearchable *bool      `json:"is_searchable,omitempty"`
}

type SearchUpdate struct {
	IsSearchable bool `json:"is_searchable,omitempty"`
}
