package domain

import (
	"context"

	mn "rrc-bot/internal/delivery/http"
	"rrc-bot/internal/menu/models"

	"github.com/google/uuid"
)

// BlockRepository определяет методы доступа к данным
// (только то, что нужно для usecase)
type BlockRepository interface {
	GetAll(ctx context.Context) ([]*models.MenuBlock, error)
	Get(ctx context.Context, ID uuid.UUID) ([]*models.MenuBlock, error)
	Create(ctx context.Context, block *models.MenuBlock) (*models.MenuBlock, error)
	Update(ctx context.Context, block *models.MenuBlock) (*models.MenuBlock, error)
	UpdateSearchVisibility(ctx context.Context, id uuid.UUID, isSearchable bool) error
}

// BlockUseCase определяет бизнес-логику
// (только то, что нужно для delivery)
type BlockUseCase interface {
	GetAll(ctx context.Context) ([]*mn.Block, error)
	Get(ctx context.Context, ID uuid.UUID) ([]*mn.Block, error)
	Create(ctx context.Context, block *mn.BlockCreate) (*mn.Block, error)
	Update(ctx context.Context, ID uuid.UUID, block *mn.BlockUpdate) (*mn.Block, error)
	UpdateSearchVisibility(ctx context.Context, id uuid.UUID, isSearchable bool) error
}
