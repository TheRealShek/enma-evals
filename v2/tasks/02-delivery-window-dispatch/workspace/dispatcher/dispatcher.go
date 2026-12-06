package dispatcher

import (
	"fmt"
	"strings"
	"sync"
	"time"

	"evaltask/domain"
)

type DispatchMode string

const (
	ModeFlexible  DispatchMode = "flexible"
	ModeScheduled DispatchMode = "scheduled"
)

// DispatchRequest holds normalized order details passed to the dispatcher.
type DispatchRequest struct {
	OrderID     string
	Destination string
	Priority    domain.Priority
	Window      *domain.TimeWindow
}

// DispatchRecord captures a persisted carrier dispatch assignment.
type DispatchRecord struct {
	ID          string             `json:"id"`
	OrderID     string             `json:"order_id"`
	Destination string             `json:"destination"`
	Carrier     string             `json:"carrier"`
	Priority    domain.Priority    `json:"priority"`
	Mode        DispatchMode       `json:"mode"`
	Window      *domain.TimeWindow `json:"window,omitempty"`
	CreatedAt   time.Time          `json:"created_at"`
}

// Service assigns carriers and records dispatches.
type Service struct {
	mu      sync.Mutex
	seq     int
	records []DispatchRecord
	nowFn   func() time.Time
}

// NewService constructs a dispatcher Service.
func NewService(nowFn func() time.Time) *Service {
	if nowFn == nil {
		nowFn = func() time.Time { return time.Now().UTC() }
	}

	return &Service{nowFn: nowFn}
}

// Dispatch validates a DispatchRequest and creates a DispatchRecord.
func (s *Service) Dispatch(req DispatchRequest) (DispatchRecord, error) {
	prio := req.Priority
	if prio == "" {
		prio = domain.PriorityStandard
	}

	order := domain.DeliveryOrder{
		ID:          strings.TrimSpace(req.OrderID),
		Destination: strings.TrimSpace(req.Destination),
		Priority:    prio,
		Window:      req.Window,
	}

	if err := domain.ValidateOrder(order); err != nil {
		return DispatchRecord{}, err
	}

	mode := ModeFlexible
	var windowCopy *domain.TimeWindow
	if req.Window != nil {
		mode = ModeScheduled
		w := *req.Window
		windowCopy = &w
	}

	carrier := selectCarrier(order.Destination, order.Priority, mode)

	s.mu.Lock()
	defer s.mu.Unlock()

	s.seq++
	rec := DispatchRecord{
		ID:          fmt.Sprintf("dsp-%04d", s.seq),
		OrderID:     order.ID,
		Destination: order.Destination,
		Carrier:     carrier,
		Priority:    order.Priority,
		Mode:        mode,
		Window:      windowCopy,
		CreatedAt:   s.nowFn().UTC(),
	}
	s.records = append(s.records, rec)

	return rec, nil
}

// Records returns a copy of all recorded dispatches.
func (s *Service) Records() []DispatchRecord {
	s.mu.Lock()
	defer s.mu.Unlock()

	out := make([]DispatchRecord, len(s.records))
	copy(out, s.records)
	return out
}

func selectCarrier(destination string, priority domain.Priority, mode DispatchMode) string {
	upper := strings.ToUpper(destination)
	if mode == ModeScheduled && priority == domain.PriorityExpress {
		return "metro-courier-priority"
	}

	if mode == ModeScheduled {
		return "metro-courier-slot"
	}

	if strings.Contains(upper, "REMOTE") {
		return "regional-freight"
	}

	return "ground-standard"
}
