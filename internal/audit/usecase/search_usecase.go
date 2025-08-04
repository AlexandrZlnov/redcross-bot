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
	if err := s.searchRepo.LogSearch(ctx, nil, normalizedTag, len(results)); err != nil {
		logger.Error("Failed to log search query", err, "Query", normalizedTag)
		// Не возвращаем ошибку, т.к поиск в любом случае рабоатет
	}
	logger.Info("Found items for tag", "Len of results", len(results), "Tag", normalizedTag)
	return results, nil
}

func (s *SearchService) GetTopQueries(ctx context.Context) ([]*domain.QueryStats, error) {
	stats, err := s.searchRepo.GetTopQueries(ctx)
	if err != nil {
		logger.Error("Failed to get top queries", err)
		return nil, fmt.Errorf("failed to get top queries: %w", err)
	}

	logger.Info("Retrieved top queries", "Count", len(stats))
	return stats, nil
}

func (s *SearchService) GetWorstQueries(ctx context.Context) ([]*domain.QueryStats, error) {
	stats, err := s.searchRepo.GetWorstQueries(ctx)
	if err != nil {
		logger.Error("Failed to get worst queries", err)
		return nil, fmt.Errorf("failed to get worst queries: %w", err)
	}

	logger.Info("Retrieved worst queries", "Count", len(stats))
	return stats, nil
}
