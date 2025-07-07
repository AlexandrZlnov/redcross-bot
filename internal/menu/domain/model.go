package domain

import (
	"time"

	"github.com/google/uuid"
)

// Block - MenuBlock represents a menu item in the system
type Block struct {
	ID           uuid.UUID  `json:"id"`
	Title        *string    `json:"title"`
	Content      *string    `json:"content"`
	ParentID     *uuid.UUID `json:"parentId,omitempty"`
	Tags         []string   `json:"tags"`
	IsSearchable bool       `json:"isSearchable"`
	CreatedAt    time.Time  `json:"createdAt"`
	UpdatedAt    time.Time  `json:"updatedAt"`
}

// BlockCreate MenuBlockCreate represents the data needed to create a new menu block
type BlockCreate struct {
	Title        string     `json:"title" validate:"required"`
	Content      string     `json:"content,omitempty"`
	ParentID     *uuid.UUID `json:"parentId,omitempty"`
	Tags         []string   `json:"tags,omitempty"`
	IsSearchable bool       `json:"isSearchable,omitempty"`
}

// BlockUpdate MenuBlockUpdate represents the data needed to update a menu block
type BlockUpdate struct {
	Title        string   `json:"title,omitempty"`
	Content      string   `json:"content,omitempty"`
	Tags         []string `json:"tags,omitempty"`
	IsSearchable *bool    `json:"isSearchable,omitempty"`
}
