package models

import (
	"time"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

type MenuBlock struct {
	ID           uuid.UUID      `db:"id"`
	ParentID     *uuid.UUID     `db:"parent_id"`
	Title        *string        `db:"title"`
	Description  *string        `db:"description"`
	Content      *string        `db:"content"`
	Link         *string        `db:"link"`
	IsSearchable bool           `db:"is_searchable"`
	CreatedAt    time.Time      `db:"created_at"`
	UpdatedAt    time.Time      `db:"updated_at"`
	Tags         pq.StringArray `db:"tags"`
}
