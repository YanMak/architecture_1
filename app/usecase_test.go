package app

import (
	"context"
	"lesson/adapters/outbound/repo/memory"
	"testing"
)

func TestIncrementAndGetCounter(t *testing.T) {
	repo := memory.New()
	inc := IncrementCounterHandler{Repo: repo}
	get := GetCounterHandler{Repo: repo}

	// increment
	err := inc.Handle(context.Background(), IncrementCounter{ID: "kitchen", By: 3})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	// query
	view, err := get.Handle(context.Background(), GetCounter{ID: "kitchen"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if view.Value != 3 {
		t.Fatalf("expected 3, got %d", view.Value)
	}
}

func TestIncrement_Validation(t *testing.T) {
	repo := memory.New()
	inc := IncrementCounterHandler{Repo: repo}

	err := inc.Handle(context.Background(), IncrementCounter{ID: "kitchen", By: 0})
	if err == nil {
		t.Fatalf("expected validation error, got nil")
	}
}
