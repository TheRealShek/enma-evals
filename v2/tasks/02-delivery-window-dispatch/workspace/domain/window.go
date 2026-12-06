package domain

import (
	"fmt"
	"strings"
	"time"
)

// TimeWindow represents a half-open [Start, End) delivery appointment window.
type TimeWindow struct {
	Start time.Time `json:"start"`
	End   time.Time `json:"end"`
}

// Validate verifies that both bounds are non-zero and Start precedes End.
func (w TimeWindow) Validate() error {
	if w.Start.IsZero() || w.End.IsZero() {
		return fmt.Errorf("%w: both start and end must be set", ErrInvalidWindow)
	}

	if !w.Start.Before(w.End) {
		return fmt.Errorf("%w: start (%s) must be before end (%s)", ErrInvalidWindow, w.Start.Format(time.RFC3339), w.End.Format(time.RFC3339))
	}

	return nil
}

// NewTimeWindow creates and validates a required TimeWindow in UTC.
func NewTimeWindow(start, end time.Time) (*TimeWindow, error) {
	w := TimeWindow{
		Start: start.UTC(),
		End:   end.UTC(),
	}
	if err := w.Validate(); err != nil {
		return nil, err
	}

	return &w, nil
}

// OptionalWindow builds a TimeWindow when both timestamps are provided, or nil when neither is set.
func OptionalWindow(start, end *time.Time) (*TimeWindow, error) {
	if start == nil && end == nil {
		return nil, nil
	}

	if start == nil || end == nil {
		return nil, fmt.Errorf("%w: window requires both start and end", ErrInvalidWindow)
	}

	return NewTimeWindow(*start, *end)
}

// ParseWindowPair parses optional RFC3339 start and end strings into a TimeWindow.
func ParseWindowPair(startRaw, endRaw string) (*TimeWindow, error) {
	s := strings.TrimSpace(startRaw)
	e := strings.TrimSpace(endRaw)

	if s == "" && e == "" {
		return nil, nil
	}

	if s == "" || e == "" {
		return nil, fmt.Errorf("%w: window requires both window_start and window_end", ErrInvalidWindow)
	}

	start, err := time.Parse(time.RFC3339, s)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid start timestamp: %v", ErrInvalidWindow, err)
	}

	end, err := time.Parse(time.RFC3339, e)
	if err != nil {
		return nil, fmt.Errorf("%w: invalid end timestamp: %v", ErrInvalidWindow, err)
	}

	return NewTimeWindow(start, end)
}
