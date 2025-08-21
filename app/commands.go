package app

import (
	"context"
	"lesson/domain"
)

type IncrementCounter struct {
	ID string
	By int
}

type IncrementCounterHandler struct {
	Repo CounterRepo
}

func (h IncrementCounterHandler) Handle(ctx context.Context, cmd IncrementCounter) error {
	// бизнес-валидация на уровне приложения
	if cmd.By <= 0 {
		return Invalid("by must be > 0")
	}
	cnt, err := h.Repo.Get(ctx, cmd.ID)
	if err != nil {
		return err
	}
	if cnt == nil {
		cnt = domain.NewCounter(cmd.ID)
	}
	cnt.Increment(cmd.By)
	return h.Repo.Save(ctx, cnt)
}
