package service

import (
	"fmt"
	"strings"
	"time"

	"evaltask/model"
)

// CreateReservation places a temporary hold on stock for an order.
func (s *InventoryService) CreateReservation(sku, orderID string, qty int, ttl time.Duration) (model.Reservation, error) {
	normalized := model.NormalizeSKU(sku)
	cleanOrderID := strings.TrimSpace(orderID)

	if err := model.ValidateReservationInput(normalized, cleanOrderID, qty, ttl); err != nil {
		return model.Reservation{}, err
	}

	return s.store.CreateReservation(normalized, cleanOrderID, qty, ttl, s.clk.Now())
}

// GetReservation fetches a reservation by ID.
func (s *InventoryService) GetReservation(id string) (model.Reservation, error) {
	cleanID := strings.TrimSpace(id)
	if cleanID == "" {
		return model.Reservation{}, fmt.Errorf("%w: reservation id is required", model.ErrInvalidInput)
	}

	return s.store.GetReservation(cleanID)
}

// ConfirmReservation transitions an active pending reservation into confirmed state.
func (s *InventoryService) ConfirmReservation(id string) (model.Reservation, error) {
	res, err := s.GetReservation(id)
	if err != nil {
		return model.Reservation{}, err
	}

	if res.Status == model.StatusConfirmed {
		return res, nil
	}

	if res.Status != model.StatusPending {
		return model.Reservation{}, fmt.Errorf("%w: cannot confirm reservation in status %s", model.ErrInvalidTransition, res.Status)
	}

	now := s.clk.Now().UTC()
	if !res.ExpiresAt.After(now) {
		return model.Reservation{}, fmt.Errorf("%w: reservation %s expired at %s", model.ErrInvalidTransition, res.ID, res.ExpiresAt.Format(time.RFC3339))
	}

	res.Status = model.StatusConfirmed
	res.UpdatedAt = now
	if err := s.store.UpdateReservation(res, "reservation.confirmed"); err != nil {
		return model.Reservation{}, err
	}

	return res, nil
}

// ReleaseReservation releases a pending or confirmed reservation hold.
func (s *InventoryService) ReleaseReservation(id string) (model.Reservation, error) {
	res, err := s.GetReservation(id)
	if err != nil {
		return model.Reservation{}, err
	}

	if res.Status == model.StatusReleased {
		return res, nil
	}

	res.Status = model.StatusReleased
	res.UpdatedAt = s.clk.Now().UTC()
	if err := s.store.UpdateReservation(res, "reservation.released"); err != nil {
		return model.Reservation{}, err
	}

	return res, nil
}

// ListOrderReservations lists all reservations associated with orderID.
func (s *InventoryService) ListOrderReservations(orderID string) ([]model.Reservation, error) {
	cleanOrderID := strings.TrimSpace(orderID)
	if cleanOrderID == "" {
		return nil, fmt.Errorf("%w: order_id is required", model.ErrInvalidInput)
	}

	return s.store.ListReservationsByOrder(cleanOrderID), nil
}

// Availability computes current on-hand, reserved, and available quantities for sku.
func (s *InventoryService) Availability(sku string) (model.Availability, error) {
	normalized := model.NormalizeSKU(sku)
	if err := model.ValidateSKU(normalized); err != nil {
		return model.Availability{}, err
	}

	item, err := s.store.GetItem(normalized)
	if err != nil {
		return model.Availability{}, err
	}

	now := s.clk.Now().UTC()
	reserved, err := s.store.ReservedQuantity(normalized, now)
	if err != nil {
		return model.Availability{}, err
	}

	available := item.OnHand - reserved
	if available < 0 {
		available = 0
	}

	return model.Availability{
		SKU:       item.SKU,
		OnHand:    item.OnHand,
		Reserved:  reserved,
		Available: available,
		AsOf:      now,
	}, nil
}
