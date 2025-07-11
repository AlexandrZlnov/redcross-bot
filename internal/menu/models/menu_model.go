package models

import (
	"time"

	"github.com/google/uuid"
)

type MenuSection struct {
	ID          uuid.UUID
	ParentID    *uuid.UUID
	Title       string
	Description string
	TextContent []byte
	Link        string
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Tags        []string
	PrevID      *uuid.UUID
	NextID      *uuid.UUID
}

type MenuSectionCreateParams struct {
	ParentID    *uuid.UUID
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

type MenuSectionWithChildren struct {
	MenuSection *MenuSection
	Children    []*MenuSection
}
