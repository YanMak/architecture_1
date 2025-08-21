package app

import "context"

type GetCounter struct{ ID string }

type CounterView struct {
	ID    string
	Value int
}

type GetCounterHandler struct{ Repo CounterRepo }

func (h GetCounterHandler) Handle(ctx context.Context, q GetCounter) (CounterView, error) {
	cnt, err := h.Repo.Get(ctx, q.ID)
	if err != nil {
		return CounterView{}, err
	}
	if cnt == nil {
		return CounterView{ID: q.ID, Value: 0}, nil
	}
	return CounterView{ID: cnt.ID, Value: cnt.Value}, nil
}
