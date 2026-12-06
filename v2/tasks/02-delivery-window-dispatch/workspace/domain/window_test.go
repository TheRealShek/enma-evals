package domain

import (
	"errors"
	"testing"
	"time"
)

func TestOptionalWindow(t *testing.T) {
	w, err := OptionalWindow(nil, nil)
	if err != nil || w != nil {
		t.Fatalf("expected (nil, nil), got (%v, %v)", w, err)
	}

	start := time.Date(2026, 7, 1, 9, 0, 0, 0, time.UTC)
	end := time.Date(2026, 7, 1, 11, 0, 0, 0, time.UTC)

	if _, err := OptionalWindow(&start, nil); !errors.Is(err, ErrInvalidWindow) {
		t.Fatalf("expected ErrInvalidWindow for missing end, got %v", err)
	}

	if _, err := OptionalWindow(&end, &start); !errors.Is(err, ErrInvalidWindow) {
		t.Fatalf("expected ErrInvalidWindow for inverted bounds, got %v", err)
	}

	w, err = OptionalWindow(&start, &end)
	if err != nil || w == nil {
		t.Fatalf("expected valid window, got (%v, %v)", w, err)
	}
	if !w.Start.Equal(start) || !w.End.Equal(end) {
		t.Fatalf("unexpected window bounds: %+v", w)
	}
}

func TestParseWindowPair(t *testing.T) {
	w, err := ParseWindowPair("", "  ")
	if err != nil || w != nil {
		t.Fatalf("expected (nil, nil), got (%v, %v)", w, err)
	}

	if _, err := ParseWindowPair("2026-07-01T09:00:00Z", ""); !errors.Is(err, ErrInvalidWindow) {
		t.Fatalf("expected ErrInvalidWindow for partial string pair, got %v", err)
	}

	w, err = ParseWindowPair("2026-07-01T09:00:00Z", "2026-07-01T12:00:00Z")
	if err != nil || w == nil {
		t.Fatalf("expected parsed window, got (%v, %v)", w, err)
	}
}
