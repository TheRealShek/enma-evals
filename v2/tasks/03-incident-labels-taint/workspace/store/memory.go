package store

import (
	"fmt"
	"slices"
	"strings"
	"sync"

	"evaltask/model"
)

// MemoryStore stores incidents in memory.
type MemoryStore struct {
	mu        sync.RWMutex
	seq       int
	incidents map[string]model.Incident
}

// NewMemoryStore initializes an empty incident store.
func NewMemoryStore() *MemoryStore {
	return &MemoryStore{
		incidents: make(map[string]model.Incident),
	}
}

// Create assigns an ID and stores a new incident.
func (m *MemoryStore) Create(inc model.Incident) model.Incident {
	m.mu.Lock()
	defer m.mu.Unlock()

	m.seq++
	inc.ID = fmt.Sprintf("inc-%04d", m.seq)
	inc.Labels = slices.Clone(inc.Labels)
	m.incidents[inc.ID] = inc

	return cloneIncident(inc)
}

// Get fetches an incident by ID.
func (m *MemoryStore) Get(id string) (model.Incident, error) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	inc, ok := m.incidents[id]
	if !ok {
		return model.Incident{}, fmt.Errorf("%w: %s", model.ErrNotFound, id)
	}

	return cloneIncident(inc), nil
}

// Save updates an existing incident.
func (m *MemoryStore) Save(inc model.Incident) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	if _, ok := m.incidents[inc.ID]; !ok {
		return fmt.Errorf("%w: %s", model.ErrNotFound, inc.ID)
	}

	m.incidents[inc.ID] = cloneIncident(inc)
	return nil
}

// ListByLabel returns incidents containing the exact normalized label, sorted by ID.
func (m *MemoryStore) ListByLabel(label string) []model.Incident {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var out []model.Incident
	for _, inc := range m.incidents {
		if slices.Contains(inc.Labels, label) {
			out = append(out, cloneIncident(inc))
		}
	}

	slices.SortFunc(out, func(a, b model.Incident) int {
		return strings.Compare(a.ID, b.ID)
	})

	return out
}

func cloneIncident(inc model.Incident) model.Incident {
	inc.Labels = slices.Clone(inc.Labels)
	return inc
}
