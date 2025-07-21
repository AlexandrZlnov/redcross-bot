package usecase

import (
	"context"
	"fmt"
	"strings"

	"rrc-bot/internal/audit/domain"
	"rrc-bot/internal/logger"
)

type SearchService struct {
	searchRepo domain.SearchRepository
}

func NewSearchService(searchRepo domain.SearchRepository) *SearchService {
	return &SearchService{searchRepo: searchRepo}
}

func (s *SearchService) Search(ctx context.Context, tag string) ([]*domain.MenuItem, error) {
	normalizedTag := strings.TrimSpace(strings.ToLower(tag))

	if normalizedTag == "" {
		logger.Info("Empty search tag received, returning no results.")
		return []*domain.MenuItem{}, nil
	}

	logger.Info("Searching for", "tag", normalizedTag)
	results, err := s.searchRepo.Search(ctx, normalizedTag)
	if err != nil {
		logger.Error("SearchRepository returned an error: %v", err)
		return nil, fmt.Errorf("failed to get search results from repository: %w", err)
	}

	logger.Info("Found items for tag", "Len of results", len(results), "Tag", normalizedTag)
	return results, nil
}

// Заглушка для тестирования
func (s *SearchService) GetTopQueries(ctx context.Context) (any, error) {
	return nil, nil
}

// Заглушка для тестирования
func (s *SearchService) GetWorstQueries(ctx context.Context) (any, error) {
	return nil, nil
}
