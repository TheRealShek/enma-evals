package model

import (
	"fmt"
	"strings"
	"time"
	"unicode"
)

// NormalizeSKU canonicalizes a SKU string for storage and lookup.
func NormalizeSKU(raw string) string {
	return strings.ToUpper(strings.TrimSpace(raw))
}

// ValidateSKU verifies a non-empty SKU containing ASCII letters, digits, or hyphens.
func ValidateSKU(sku string) error {
	if sku == "" || len(sku) > 64 {
		return fmt.Errorf("%w: sku length must be between 1 and 64", ErrInvalidInput)
	}

	for _, r := range sku {
		if !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != '-' && r != '_' {
			return fmt.Errorf("%w: sku contains unsupported character %q", ErrInvalidInput, r)
		}
	}

	return nil
}

// ValidateItem validates item fields before persistence.
func ValidateItem(item Item) error {
	if err := ValidateSKU(item.SKU); err != nil {
		return err
	}

	if strings.TrimSpace(item.Name) == "" {
		return fmt.Errorf("%w: item name is required", ErrInvalidInput)
	}

	if item.OnHand < 0 {
		return fmt.Errorf("%w: on_hand cannot be negative", ErrInvalidInput)
	}

	if item.ReorderThreshold < 0 {
		return fmt.Errorf("%w: reorder_threshold cannot be negative", ErrInvalidInput)
	}

	return nil
}

// ValidateReservationInput checks fields needed to create a new reservation hold.
func ValidateReservationInput(sku, orderID string, qty int, ttl time.Duration) error {
	if err := ValidateSKU(sku); err != nil {
		return err
	}

	if strings.TrimSpace(orderID) == "" {
		return fmt.Errorf("%w: order_id is required", ErrInvalidInput)
	}

	if qty <= 0 {
		return fmt.Errorf("%w: quantity must be positive", ErrInvalidInput)
	}

	if ttl <= 0 {
		return fmt.Errorf("%w: ttl must be positive", ErrInvalidInput)
	}

	return nil
}
