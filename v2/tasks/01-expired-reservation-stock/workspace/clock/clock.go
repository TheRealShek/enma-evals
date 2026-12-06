package clock

import (
	"sync"
	"time"
)

// Clock supplies the current time for reservation and availability checks.
type Clock interface {
	Now() time.Time
}

// System uses the wall clock in UTC.
type System struct{}

// Now returns the current UTC time.
func (System) Now() time.Time {
	return time.Now().UTC()
}

// Fixed provides a deterministic, thread-safe clock for tests.
type Fixed struct {
	mu  sync.RWMutex
	now time.Time
}

// NewFixed constructs a Fixed clock initialized at t in UTC.
func NewFixed(t time.Time) *Fixed {
	return &Fixed{now: t.UTC()}
}

// Now returns the current fixed timestamp.
func (f *Fixed) Now() time.Time {
	f.mu.RLock()
	defer f.mu.RUnlock()
	return f.now
}

// Set updates the fixed timestamp to t in UTC.
func (f *Fixed) Set(t time.Time) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.now = t.UTC()
}

// Advance moves the fixed clock forward by d.
func (f *Fixed) Advance(d time.Duration) {
	f.mu.Lock()
	defer f.mu.Unlock()
	f.now = f.now.Add(d)
}
