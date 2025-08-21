package domain

import "errors"

var ErrNegative = errors.New("counter cannot be negative")

type Counter struct {
	ID    string
	Value int
}

func NewCounter(id string) *Counter { return &Counter{ID: id} }

func (c *Counter) Increment(by int) { c.Value += by }

func (c *Counter) Decrement(by int) error {
	if c.Value-by < 0 {
		return ErrNegative
	}
	c.Value -= by
	return nil
}
