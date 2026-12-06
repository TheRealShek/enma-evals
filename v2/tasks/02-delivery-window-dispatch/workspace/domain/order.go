package domain

import (
	"errors"
	"fmt"
	"strings"
)

var (
	ErrInvalidOrder  = errors.New("invalid delivery order")
	ErrInvalidWindow = errors.New("invalid delivery window")
)

type Priority string

const (
	PriorityStandard Priority = "standard"
	PriorityExpress  Priority = "express"
)

type DeliveryOrder struct {
	ID          string
	Destination string
	Priority    Priority
	Window      *TimeWindow
}

// NormalizePriority maps blank priority strings to standard and validates known modes.
func NormalizePriority(raw string) (Priority, error) {
	cleaned := strings.ToLower(strings.TrimSpace(raw))
	if cleaned == "" {
		return PriorityStandard, nil
	}

	switch Priority(cleaned) {
	case PriorityStandard, PriorityExpress:
		return Priority(cleaned), nil
	default:
		return "", fmt.Errorf("%w: unsupported priority %q", ErrInvalidOrder, raw)
	}
}

// ValidateOrder checks required order metadata and optional delivery window bounds.
func ValidateOrder(order DeliveryOrder) error {
	if strings.TrimSpace(order.ID) == "" {
		return fmt.Errorf("%w: order id is required", ErrInvalidOrder)
	}

	if strings.TrimSpace(order.Destination) == "" {
		return fmt.Errorf("%w: destination is required", ErrInvalidOrder)
	}

	if order.Priority != PriorityStandard && order.Priority != PriorityExpress {
		return fmt.Errorf("%w: invalid priority %q", ErrInvalidOrder, order.Priority)
	}

	if order.Window != nil {
		if err := order.Window.Validate(); err != nil {
			return err
		}
	}

	return nil
}
