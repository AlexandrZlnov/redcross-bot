package domain

import "context"

type SearchRepository interface {
	Search(ctx context.Context, tag string) ([]*MenuItem, error)
	GetTopQueries(ctx context.Context) ([]*QueryStats, error)
	GetWorstQueries(ctx context.Context) ([]*QueryStats, error)
	LogSearch(ctx context.Context, userID *string, queryText string, resultCount int) error
}

type SearchUseCase interface {
	Search(ctx context.Context, tag string) ([]*MenuItem, error)
	GetTopQueries(ctx context.Context) ([]*QueryStats, error)
	GetWorstQueries(ctx context.Context) ([]*QueryStats, error)
}
