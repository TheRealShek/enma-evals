package model

import (
	"errors"
	"time"
)

var (
	ErrNotFound          = errors.New("resource not found")
	ErrAlreadyExists     = errors.New("resource already exists")
	ErrInsufficientStock = errors.New("insufficient available stock")
	ErrInvalidInput      = errors.New("invalid input")
	ErrInvalidTransition = errors.New("invalid reservation state transition")
)

type ReservationStatus string

const (
	StatusPending   ReservationStatus = "pending"
	StatusConfirmed ReservationStatus = "confirmed"
	StatusReleased  ReservationStatus = "released"
)

type Item struct {
	SKU              string    `json:"sku"`
	Name             string    `json:"name"`
	OnHand           int       `json:"on_hand"`
	ReorderThreshold int       `json:"reorder_threshold"`
	UpdatedAt        time.Time `json:"updated_at"`
}

type Reservation struct {
	ID        string            `json:"id"`
	SKU       string            `json:"sku"`
	OrderID   string            `json:"order_id"`
	Quantity  int               `json:"quantity"`
	Status    ReservationStatus `json:"status"`
	CreatedAt time.Time         `json:"created_at"`
	ExpiresAt time.Time         `json:"expires_at"`
	UpdatedAt time.Time         `json:"updated_at"`
}

type Availability struct {
	SKU       string    `json:"sku"`
	OnHand    int       `json:"on_hand"`
	Reserved  int       `json:"reserved"`
	Available int       `json:"available"`
	AsOf      time.Time `json:"as_of"`
}

type AuditEntry struct {
	Sequence  int64     `json:"sequence"`
	Action    string    `json:"action"`
	SKU       string    `json:"sku"`
	TargetID  string    `json:"target_id,omitempty"`
	Delta     int       `json:"delta"`
	Timestamp time.Time `json:"timestamp"`
}
