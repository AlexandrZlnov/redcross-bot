package mapper

import (
	"rrc-bot/internal/delivery/http"
	"rrc-bot/internal/menu/models"
	"time"

	"github.com/google/uuid"
)

// MenuBlockMapper provides mapping between HTTP and domain objects
type MenuBlockMapper struct{}

// NewMenuBlockMapper creates a new mapper instance
func NewMenuBlockMapper() *MenuBlockMapper {
	return &MenuBlockMapper{}
}

// ToHTTPMenuBlock converts domain MenuBlock to HTTP MenuBlock
func (m *MenuBlockMapper) ToHTTPMenuBlock(domainBlock *models.MenuBlock) *http.Block {
	return &http.Block{
		ID:           domainBlock.ID,
		Title:        domainBlock.Title,
		Content:      domainBlock.Content,
		ParentID:     domainBlock.ParentID,
		Tags:         domainBlock.Tags,
		IsSearchable: domainBlock.IsSearchable,
		CreatedAt:    domainBlock.CreatedAt,
		UpdatedAt:    domainBlock.UpdatedAt,
	}
}

// ToDomainMenuBlock converts HTTP Block to domain MenuBlock
func (m *MenuBlockMapper) ToDomainMenuBlock(httpBlock http.Block) *models.MenuBlock {
	return &models.MenuBlock{
		ID:           httpBlock.ID,
		Title:        httpBlock.Title,
		Content:      httpBlock.Content,
		ParentID:     httpBlock.ParentID,
		Tags:         httpBlock.Tags,
		IsSearchable: httpBlock.IsSearchable,
		CreatedAt:    httpBlock.CreatedAt,
		UpdatedAt:    httpBlock.UpdatedAt,
	}
}

// BlockCreateToDomain converts HTTP BlockCreate to domain MenuBlock
func (m *MenuBlockMapper) BlockCreateToDomain(httpCreate http.BlockCreate) *models.MenuBlock {
	now := time.Now()
	return &models.MenuBlock{
		Title:        &httpCreate.Title,
		Content:      &httpCreate.Content,
		ParentID:     httpCreate.ParentID,
		Tags:         httpCreate.Tags,
		IsSearchable: httpCreate.IsSearchable,
		CreatedAt:    now,
		UpdatedAt:    now,
	}
}

// BlockUpdateToDomain converts HTTP BlockUpdate to domain MenuBlock
func (m *MenuBlockMapper) BlockUpdateToDomain(id uuid.UUID, httpUpdate http.BlockUpdate) *models.MenuBlock {
	block := &models.MenuBlock{
		ID:        id,
		Title:     &httpUpdate.Title,
		Content:   &httpUpdate.Content,
		Tags:      httpUpdate.Tags,
		UpdatedAt: time.Now(),
	}

	if httpUpdate.IsSearchable != nil {
		block.IsSearchable = *httpUpdate.IsSearchable
	}

	return block
}

// ToHTTPMenuBlockList converts slice of domain MenuBlocks to HTTP MenuBlocks
func (m *MenuBlockMapper) ToHTTPMenuBlockList(domainBlocks []*models.MenuBlock) []*http.Block {
	httpBlocks := make([]*http.Block, len(domainBlocks))
	for i, block := range domainBlocks {
		httpBlocks[i] = m.ToHTTPMenuBlock(block)
	}

	return httpBlocks
}

// ToDomainMenuBlockList converts slice of HTTP MenuBlocks to domain MenuBlocks
func (m *MenuBlockMapper) ToDomainMenuBlockList(httpBlocks []http.Block) []*models.MenuBlock {
	domainBlocks := make([]*models.MenuBlock, len(httpBlocks))
	for i, block := range httpBlocks {
		domainBlocks[i] = m.ToDomainMenuBlock(block)
	}

	return domainBlocks
}

// ApplyUpdateToDomain applies HTTP BlockUpdate to existing domain MenuBlock
func (m *MenuBlockMapper) ApplyUpdateToDomain(existing *models.MenuBlock, httpUpdate http.BlockUpdate) *models.MenuBlock {
	updated := *existing // Copy existing block
	updated.UpdatedAt = time.Now()

	if httpUpdate.Title != "" {
		updated.Title = &httpUpdate.Title
	}
	if httpUpdate.Content != "" {
		updated.Content = &httpUpdate.Content
	}
	if httpUpdate.Tags != nil {
		updated.Tags = httpUpdate.Tags
	}
	if httpUpdate.IsSearchable != nil {
		updated.IsSearchable = *httpUpdate.IsSearchable
	}

	return &updated
}

// MenuBlockCreateToDomain Legacy methods for backward compatibility
func (m *MenuBlockMapper) MenuBlockCreateToDomain(httpCreate http.BlockCreate) *models.MenuBlock {
	return m.BlockCreateToDomain(httpCreate)
}

// MenuBlockUpdateToDomain - алиас для BlockUpdateToDomain
func (m *MenuBlockMapper) MenuBlockUpdateToDomain(id uuid.UUID, httpUpdate http.BlockUpdate) *models.MenuBlock {
	return m.BlockUpdateToDomain(id, httpUpdate)
}
