package scheduler

import (
	"testing"
	"time"

	"evaltask/dispatcher"
)

func TestPlannerScheduleJob(t *testing.T) {
	fixedNow := time.Date(2026, 7, 2, 8, 0, 0, 0, time.UTC)
	svc := dispatcher.NewService(func() time.Time { return fixedNow })
	planner := NewPlanner(svc)

	start := time.Date(2026, 7, 2, 13, 0, 0, 0, time.UTC)
	end := time.Date(2026, 7, 2, 15, 0, 0, 0, time.UTC)

	scheduled, err := planner.ScheduleJob(Job{
		OrderID:     "ord-plan-1",
		Destination: "100 Main St",
		Priority:    "express",
		WindowStart: &start,
		WindowEnd:   &end,
	})
	if err != nil {
		t.Fatalf("schedule windowed job: %v", err)
	}
	if scheduled.Mode != dispatcher.ModeScheduled || scheduled.Window == nil {
		t.Fatalf("expected scheduled mode with window, got %+v", scheduled)
	}
	if !scheduled.Window.Start.Equal(start) || !scheduled.Window.End.Equal(end) {
		t.Fatalf("unexpected window bounds: got %+v, want [%s, %s)", scheduled.Window, start.Format(time.RFC3339), end.Format(time.RFC3339))
	}

	flex, err := planner.ScheduleJob(Job{
		OrderID:     "ord-plan-2",
		Destination: "200 Oak Ave",
	})
	if err != nil {
		t.Fatalf("schedule flexible job: %v", err)
	}
	if flex.Mode != dispatcher.ModeFlexible || flex.Window != nil {
		t.Fatalf("expected flexible mode with nil window, got %+v", flex)
	}
}
