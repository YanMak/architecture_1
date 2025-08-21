package app

import (
	"context"

	"lesson/domain"
)

type CounterRepo interface {
	Get(ctx context.Context, id string) (*domain.Counter, error)
	Save(ctx context.Context, c *domain.Counter) error
}
