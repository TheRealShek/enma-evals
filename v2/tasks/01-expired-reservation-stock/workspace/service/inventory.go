package service

import (
	"fmt"
	"strings"

	"evaltask/clock"
	"evaltask/model"
	"evaltask/store"
)

// InventoryService manages catalog items and stock reservations.
type InventoryService struct {
	store *store.MemoryStore
	clk   clock.Clock
}

// NewInventoryService creates an InventoryService backed by store and clock.
func NewInventoryService(st *store.MemoryStore, clk clock.Clock) *InventoryService {
	if clk == nil {
		clk = clock.System{}
	}

	return &InventoryService{
		store: st,
		clk:   clk,
	}
}

// RegisterItem validates and persists a new catalog item.
func (s *InventoryService) RegisterItem(sku, name string, onHand, reorderThreshold int) (model.Item, error) {
	item := model.Item{
		SKU:              model.NormalizeSKU(sku),
		Name:             strings.TrimSpace(name),
		OnHand:           onHand,
		ReorderThreshold: reorderThreshold,
		UpdatedAt:        s.clk.Now().UTC(),
	}

	if err := model.ValidateItem(item); err != nil {
		return model.Item{}, err
	}

	return s.store.CreateItem(item)
}

// GetItem returns a catalog item by SKU.
func (s *InventoryService) GetItem(sku string) (model.Item, error) {
	normalized := model.NormalizeSKU(sku)
	if err := model.ValidateSKU(normalized); err != nil {
		return model.Item{}, err
	}

	return s.store.GetItem(normalized)
}

// ListItems returns all catalog items sorted by SKU.
func (s *InventoryService) ListItems() []model.Item {
	return s.store.ListItems()
}

// Restock adds positive stock quantity to an existing SKU.
func (s *InventoryService) Restock(sku string, delta int) (model.Item, error) {
	normalized := model.NormalizeSKU(sku)
	if err := model.ValidateSKU(normalized); err != nil {
		return model.Item{}, err
	}

	if delta <= 0 {
		return model.Item{}, fmt.Errorf("%w: restock delta must be positive", model.ErrInvalidInput)
	}

	return s.store.RestockItem(normalized, delta, s.clk.Now())
}

// ListLowStock returns items whose current available stock is at or below ReorderThreshold.
func (s *InventoryService) ListLowStock() ([]model.Availability, error) {
	items := s.store.ListItems()
	now := s.clk.Now()
	var low []model.Availability

	for _, item := range items {
		reserved, err := s.store.ReservedQuantity(item.SKU, now)
		if err != nil {
			return nil, err
		}

		available := item.OnHand - reserved
		if available < 0 {
			available = 0
		}

		if available <= item.ReorderThreshold {
			low = append(low, model.Availability{
				SKU:       item.SKU,
				OnHand:    item.OnHand,
				Reserved:  reserved,
				Available: available,
				AsOf:      now.UTC(),
			})
		}
	}

	return low, nil
}

// ListAudit returns the recorded inventory audit trail.
func (s *InventoryService) ListAudit() []model.AuditEntry {
	return s.store.ListAudit()
}
