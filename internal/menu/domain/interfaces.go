package domain

import (
	"context"

	"rrc-bot/internal/menu/models"

	"github.com/google/uuid"
)

// BlockRepository определяет методы доступа к данным
// (только то, что нужно для usecase)
type BlockRepository interface {
	GetAll(ctx context.Context) ([]*models.MenuBlock, error)
	GetTopLevel(ctx context.Context) ([]*models.MenuBlock, error)
	Get(ctx context.Context, ID uuid.UUID) ([]*models.MenuBlock, error)
	Create(ctx context.Context, block *models.MenuBlock) (*models.MenuBlock, error)
	Update(ctx context.Context, block *models.MenuBlock) (*models.MenuBlock, error)
	UpdateSearchVisibility(ctx context.Context, id uuid.UUID, isSearchable bool) error

	GetBlockContent(ctx context.Context, blockID uuid.UUID) (string, error)

	DeleteMenuBlock(ctx context.Context, id uuid.UUID) error

	GetBlockByID(ctx context.Context, ID uuid.UUID) (*models.MenuBlock, error)
}

// BlockUseCase определяет бизнес-логику
// (только то, что нужно для delivery)
type BlockUseCase interface {
	GetAll(ctx context.Context) ([]*Block, error)
	GetTopLevel(ctx context.Context) ([]*Block, error)
	Get(ctx context.Context, ID uuid.UUID) ([]*Block, error)
	Create(ctx context.Context, block *BlockCreate) (*Block, error)
	Update(ctx context.Context, ID uuid.UUID, block *BlockUpdate) (*Block, error)
	UpdateSearchVisibility(ctx context.Context, id uuid.UUID, isSearchable bool) error

	GetBlockContent(ctx context.Context, blockID uuid.UUID) (string, error)

	DeleteMenuBlock(ctx context.Context, id uuid.UUID) error

	GetBlockByID(ctx context.Context, ID uuid.UUID) (*Block, error)
}
