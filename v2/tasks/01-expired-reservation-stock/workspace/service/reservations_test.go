package service

import (
	"errors"
	"testing"
	"time"

	"evaltask/clock"
	"evaltask/model"
	"evaltask/store"
)

func TestReservationTransitionsAndStockGuard(t *testing.T) {
	start := time.Date(2026, 6, 2, 9, 0, 0, 0, time.UTC)
	clk := clock.NewFixed(start)
	svc := NewInventoryService(store.NewMemoryStore(), clk)

	if _, err := svc.RegisterItem("sku-bolt", "Bolt", 5, 1); err != nil {
		t.Fatalf("register item: %v", err)
	}

	res, err := svc.CreateReservation("sku-bolt", "ord-10", 3, 30*time.Second)
	if err != nil {
		t.Fatalf("create reservation: %v", err)
	}

	if _, err := svc.CreateReservation("sku-bolt", "ord-11", 3, 30*time.Second); !errors.Is(err, model.ErrInsufficientStock) {
		t.Fatalf("expected ErrInsufficientStock, got %v", err)
	}

	clk.Set(start.Add(30 * time.Second))
	if _, err := svc.ConfirmReservation(res.ID); !errors.Is(err, model.ErrInvalidTransition) {
		t.Fatalf("expected ErrInvalidTransition at expiry boundary, got %v", err)
	}

	// Expired stock becomes available again for a new hold.
	next, err := svc.CreateReservation("sku-bolt", "ord-12", 4, 60*time.Second)
	if err != nil {
		t.Fatalf("create reservation after expiry: %v", err)
	}

	confirmed, err := svc.ConfirmReservation(next.ID)
	if err != nil {
		t.Fatalf("confirm valid reservation: %v", err)
	}
	if confirmed.Status != model.StatusConfirmed {
		t.Fatalf("status = %s, want confirmed", confirmed.Status)
	}
}
