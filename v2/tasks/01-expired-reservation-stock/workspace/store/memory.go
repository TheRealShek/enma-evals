package store

import (
	"fmt"
	"slices"
	"strings"
	"sync"
	"time"

	"evaltask/model"
)

// MemoryStore stores inventory items, reservations, and audit logs in memory.
type MemoryStore struct {
	mu           sync.RWMutex
	items        map[string]model.Item
	reservations map[string]model.Reservation
	audit        []model.AuditEntry
	nextAuditSeq int64
	nextResSeq   int64
}

// NewMemoryStore initializes an empty MemoryStore.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		items:        make(map[string]model.Item),
		reservations: make(map[string]model.Reservation),
	}
}

// CreateItem inserts a new SKU into the catalog.
func (m *MemoryStore) CreateItem(item model.Item) (model.Item, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, exists := m.items[item.SKU]; exists {
		return model.Item{}, fmt.Errorf("%w: item %s", model.ErrAlreadyExists, item.SKU)
	}

	m.items[item.SKU] = item
	m.appendAuditLocked("item.created", item.SKU, item.SKU, item.OnHand, item.UpdatedAt)

	return item, nil
}

// GetItem fetches an item by normalized SKU.
func (m *MemoryStore) GetItem(sku string) (model.Item, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	item, ok := m.items[sku]
	if !ok {
		return model.Item{}, fmt.Errorf("%w: item %s", model.ErrNotFound, sku)
	}

	return item, nil
}

// UpdateItem replaces an existing SKU record.
func (m *MemoryStore) UpdateItem(item model.Item) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.items[item.SKU]; !ok {
		return fmt.Errorf("%w: item %s", model.ErrNotFound, item.SKU)
	}

	m.items[item.SKU] = item
	return nil
}

// ListItems returns all catalog items sorted by SKU.
func (m *MemoryStore) ListItems() []model.Item {
	m.mu.RLock()
	defer m.mu.RUnlock()

	out := make([]model.Item, 0, len(m.items))
	for _, item := range m.items {
		out = append(out, item)
	}

	slices.SortFunc(out, func(a, b model.Item) int {
		return strings.Compare(a.SKU, b.SKU)
	})

	return out
}

// RestockItem atomically adds delta to an item's on-hand count and records an audit entry.
func (m *MemoryStore) RestockItem(sku string, delta int, now time.Time) (model.Item, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	item, ok := m.items[sku]
	if !ok {
		return model.Item{}, fmt.Errorf("%w: item %s", model.ErrNotFound, sku)
	}

	item.OnHand += delta
	item.UpdatedAt = now.UTC()
	m.items[sku] = item
	m.appendAuditLocked("item.restocked", sku, sku, delta, now)

	return item, nil
}

// CreateReservation stores a pending reservation hold if available stock covers it.
func (m *MemoryStore) CreateReservation(sku, orderID string, qty int, ttl time.Duration, now time.Time) (model.Reservation, error) {
	m.mu.Lock()
	defer m.mu.Unlock()

	item, ok := m.items[sku]
	if !ok {
		return model.Reservation{}, fmt.Errorf("%w: item %s", model.ErrNotFound, sku)
	}

	reserved := m.reservedQuantityLocked(sku, now)
	available := item.OnHand - reserved
	if available < qty {
		return model.Reservation{}, fmt.Errorf("%w: need %d, available %d", model.ErrInsufficientStock, qty, available)
	}

	m.nextResSeq++
	id := fmt.Sprintf("res-%04d", m.nextResSeq)
	ts := now.UTC()

	res := model.Reservation{
		ID:        id,
		SKU:       sku,
		OrderID:   orderID,
		Quantity:  qty,
		Status:    model.StatusPending,
		CreatedAt: ts,
		ExpiresAt: ts.Add(ttl),
		UpdatedAt: ts,
	}

	m.reservations[id] = res
	m.appendAuditLocked("reservation.created", sku, id, qty, ts)

	return res, nil
}

// GetReservation fetches a reservation by ID.
func (m *MemoryStore) GetReservation(id string) (model.Reservation, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	res, ok := m.reservations[id]
	if !ok {
		return model.Reservation{}, fmt.Errorf("%w: reservation %s", model.ErrNotFound, id)
	}

	return res, nil
}

// UpdateReservation persists state changes on an existing reservation and logs an audit entry.
func (m *MemoryStore) UpdateReservation(res model.Reservation, action string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.reservations[res.ID]; !ok {
		return fmt.Errorf("%w: reservation %s", model.ErrNotFound, res.ID)
	}

	m.reservations[res.ID] = res
	m.appendAuditLocked(action, res.SKU, res.ID, res.Quantity, res.UpdatedAt)

	return nil
}

// ListReservationsByOrder returns all reservations for an order sorted by ID.
func (m *MemoryStore) ListReservationsByOrder(orderID string) []model.Reservation {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var out []model.Reservation
	for _, res := range m.reservations {
		if res.OrderID == orderID {
			out = append(out, res)
		}
	}

	slices.SortFunc(out, func(a, b model.Reservation) int {
		return strings.Compare(a.ID, b.ID)
	})

	return out
}

// ReservedQuantity returns total reserved units for sku at timestamp now.
func (m *MemoryStore) ReservedQuantity(sku string, now time.Time) (int, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	if _, ok := m.items[sku]; !ok {
		return 0, fmt.Errorf("%w: item %s", model.ErrNotFound, sku)
	}

	return m.reservedQuantityLocked(sku, now), nil
}

// ListAudit returns a snapshot of recorded inventory audit entries.
func (m *MemoryStore) ListAudit() []model.AuditEntry {
	m.mu.RLock()
	defer m.mu.RUnlock()

	out := make([]model.AuditEntry, len(m.audit))
	copy(out, m.audit)

	return out
}

func (m *MemoryStore) reservedQuantityLocked(sku string, now time.Time) int {
	reserved := 0

	for _, res := range m.reservations {
		if res.SKU != sku {
			continue
		}

		switch res.Status {
		case model.StatusConfirmed:
			reserved += res.Quantity
		case model.StatusPending:
			if !res.ExpiresAt.Before(now) {
				reserved += res.Quantity
			}
		}
	}

	return reserved
}

func (m *MemoryStore) appendAuditLocked(action, sku, targetID string, delta int, ts time.Time) {
	m.nextAuditSeq++
	m.audit = append(m.audit, model.AuditEntry{
		Sequence:  m.nextAuditSeq,
		Action:    action,
		SKU:       sku,
		TargetID:  targetID,
		Delta:     delta,
		Timestamp: ts.UTC(),
	})
}
