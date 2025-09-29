package usecase

import (
	"context"
	"fmt"

	"rrc-bot/internal/adapter/mapper"
	"rrc-bot/internal/menu/domain"

	"github.com/google/uuid"
)

type menuBlockUseCase struct {
	repo   domain.BlockRepository
	mapper *mapper.MenuBlockMapper
}

func NewMenuBlockUseCase(repo domain.BlockRepository) domain.BlockUseCase {
	return &menuBlockUseCase{
		repo:   repo,
		mapper: mapper.NewMenuBlockMapper(),
	}
}

func (uc *menuBlockUseCase) GetAll(ctx context.Context) ([]*domain.Block, error) {
	blocks, err := uc.repo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	menuBlocks := uc.mapper.ToHTTPMenuBlockList(blocks)

	return menuBlocks, nil
}

func (uc *menuBlockUseCase) Create(ctx context.Context, blockCreate *domain.BlockCreate) (*domain.Block, error) {
	domainBlock := uc.mapper.BlockCreateToDomain(*blockCreate)

	createdBlock, err := uc.repo.Create(ctx, domainBlock)
	if err != nil {
		return nil, err
	}

	httpBlock := uc.mapper.ToHTTPMenuBlock(createdBlock)

	return httpBlock, nil
}

func (uc *menuBlockUseCase) Update(ctx context.Context, ID uuid.UUID, blockUpdate *domain.BlockUpdate) (*domain.Block, error) {
	domainBlock := uc.mapper.BlockUpdateToDomain(ID, *blockUpdate)

	updatedBlock, err := uc.repo.Update(ctx, domainBlock)
	if err != nil {
		return nil, err
	}

	httpBlock := uc.mapper.ToHTTPMenuBlock(updatedBlock)

	return httpBlock, nil
}

func (uc *menuBlockUseCase) UpdateSearchVisibility(ctx context.Context, id uuid.UUID, isSearchable bool) error {
	return uc.repo.UpdateSearchVisibility(ctx, id, isSearchable)
}

func (uc *menuBlockUseCase) Get(ctx context.Context, ID uuid.UUID) ([]*domain.Block, error) {
	blocks, err := uc.repo.Get(ctx, ID)
	if err != nil {
		return nil, err
	}

	return uc.mapper.ToHTTPMenuBlockList(blocks), nil
}
func (uc *menuBlockUseCase) GetTopLevel(ctx context.Context) ([]*domain.Block, error) {
	blocks, err := uc.repo.GetTopLevel(ctx)
	if err != nil {
		return nil, err
	}

	menuBlocks := uc.mapper.ToHTTPMenuBlockList(blocks)

	return menuBlocks, nil
}

func (uc *menuBlockUseCase) GetBlockContent(ctx context.Context, blockID uuid.UUID) (string, error) {
	content, err := uc.repo.GetBlockContent(ctx, blockID)
	if err != nil {
		return "", fmt.Errorf("blockUseCase.GetBlockContent: %w", err)
	}
	return content, nil
}

func (uc *menuBlockUseCase) DeleteMenuBlock(ctx context.Context, id uuid.UUID) error {
	return uc.repo.DeleteMenuBlock(ctx, id)
}

func (uc *menuBlockUseCase) GetBlockByID(ctx context.Context, id uuid.UUID) (*domain.Block, error) {
	block, err := uc.repo.GetBlockByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("blockUseCase.GetBlockContent: %w", err)
	}
	menuBlock := uc.mapper.ToHTTPMenuBlockSingle(block)
	return menuBlock, nil
}
