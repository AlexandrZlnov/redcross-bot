package domain

import "context"

type SearchRepository interface {
	Search(ctx context.Context, tag string) ([]*MenuItem, error)
	GetTopQueries(ctx context.Context) (any, error)
	GetWorstQueries(ctx context.Context) (any, error)
}

type SearchUseCase interface {
	Search(ctx context.Context, tag string) ([]*MenuItem, error)
	GetTopQueries(ctx context.Context) (any, error)
	GetWorstQueries(ctx context.Context) (any, error)
}
