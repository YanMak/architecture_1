package memory

import (
	"context"

	"lesson/domain"
)

type Repo struct {
	store map[string]*domain.Counter
}

func New() *Repo { return &Repo{store: map[string]*domain.Counter{}} }

func (m *Repo) Get(ctx context.Context, id string) (*domain.Counter, error) {
	c, ok := m.store[id]
	if !ok {
		return nil, nil
	}
	cp := *c
	return &cp, nil
}

func (m *Repo) Save(ctx context.Context, c *domain.Counter) error {
	cp := *c
	m.store[c.ID] = &cp
	return nil
}
