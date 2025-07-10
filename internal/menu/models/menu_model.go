package models

import (
	"time"

	"github.com/google/uuid"
)

type MenuSection struct {
	ID          uuid.UUID
	ParentID    *uuid.UUID
	PrevID      *uuid.UUID
	NextID      *uuid.UUID
	Title       string
	Description string
	TextContent []byte
	Link        string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Tags        []string
}

type MenuSectionCreateParams struct {
	ParentID    *uuid.UUID
	PrevID      *uuid.UUID
	NextID      *uuid.UUID
	Title       string
	Description string
	TextContent []byte
	Link        string
	Tags        []string
}

type MenuSectionUpdateParams struct {
	Title       *string
	Description *string
	TextContent *[]byte
	Link        *string
	Tags        *[]string
}
