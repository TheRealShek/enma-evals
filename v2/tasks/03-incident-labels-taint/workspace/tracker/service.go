package tracker

import (
	"fmt"
	"strings"
	"time"

	"evaltask/model"
	"evaltask/store"
	"evaltask/validate"
)

// Service coordinates incident creation, labeling, and status transitions.
type Service struct {
	store *store.MemoryStore
	nowFn func() time.Time
}

// NewService constructs a tracker Service.
func NewService(st *store.MemoryStore, nowFn func() time.Time) *Service {
	if nowFn == nil {
		nowFn = func() time.Time { return time.Now().UTC() }
	}

	return &Service{
		store: st,
		nowFn: nowFn,
	}
}

// OpenIncident validates inputs and creates a new open incident.
func (s *Service) OpenIncident(title, description, severity string, labels []string) (model.Incident, error) {
	cleanTitle, err := validate.ValidateTitle(title)
	if err != nil {
		return model.Incident{}, err
	}

	sev, err := validate.NormalizeSeverity(severity)
	if err != nil {
		return model.Incident{}, err
	}

	normLabels, err := validate.NormalizeLabels(labels)
	if err != nil {
		return model.Incident{}, err
	}

	now := s.nowFn().UTC()
	inc := model.Incident{
		Title:       cleanTitle,
		Description: strings.TrimSpace(description),
		Severity:    sev,
		Status:      model.StatusOpen,
		Labels:      normLabels,
		CreatedAt:   now,
		UpdatedAt:   now,
	}

	return s.store.Create(inc), nil
}

// AddLabels appends validated labels to an existing non-closed incident.
func (s *Service) AddLabels(id string, labels []string) (model.Incident, error) {
	inc, err := s.store.Get(strings.TrimSpace(id))
	if err != nil {
		return model.Incident{}, err
	}

	if inc.Status == model.StatusClosed {
		return model.Incident{}, fmt.Errorf("%w: cannot label closed incident", model.ErrInvalidTransition)
	}

	combined := append(inc.Labels, labels...)
	normLabels, err := validate.NormalizeLabels(combined)
	if err != nil {
		return model.Incident{}, err
	}

	inc.Labels = normLabels
	inc.UpdatedAt = s.nowFn().UTC()
	if err := s.store.Save(inc); err != nil {
		return model.Incident{}, err
	}

	return inc, nil
}

// Mitigate marks an open incident as mitigated.
func (s *Service) Mitigate(id string) (model.Incident, error) {
	inc, err := s.store.Get(strings.TrimSpace(id))
	if err != nil {
		return model.Incident{}, err
	}

	if inc.Status != model.StatusOpen {
		return model.Incident{}, fmt.Errorf("%w: expected open incident, got %s", model.ErrInvalidTransition, inc.Status)
	}

	inc.Status = model.StatusMitigated
	inc.UpdatedAt = s.nowFn().UTC()
	if err := s.store.Save(inc); err != nil {
		return model.Incident{}, err
	}

	return inc, nil
}

// Close transitions an incident to closed.
func (s *Service) Close(id string) (model.Incident, error) {
	inc, err := s.store.Get(strings.TrimSpace(id))
	if err != nil {
		return model.Incident{}, err
	}

	if inc.Status == model.StatusClosed {
		return inc, nil
	}

	inc.Status = model.StatusClosed
	inc.UpdatedAt = s.nowFn().UTC()
	if err := s.store.Save(inc); err != nil {
		return model.Incident{}, err
	}

	return inc, nil
}

// SearchByLabel returns incidents matching label after normalizing the query label.
func (s *Service) SearchByLabel(label string) ([]model.Incident, error) {
	norm, err := validate.NormalizeLabel(label)
	if err != nil {
		return nil, err
	}

	return s.store.ListByLabel(norm), nil
}
