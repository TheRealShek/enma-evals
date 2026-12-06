package tracker

import (
	"errors"
	"slices"
	"testing"
	"time"

	"evaltask/model"
	"evaltask/store"
)

func TestIncidentLifecycleWithPaddedLabels(t *testing.T) {
	fixedNow := time.Date(2026, 11, 18, 10, 0, 0, 0, time.UTC)
	svc := NewService(store.NewMemoryStore(), func() time.Time { return fixedNow })

	inc, err := svc.OpenIncident(
		"EU webhook delay",
		"Delayed delivery on EU ingest nodes",
		"SEV2",
		[]string{"  Webhook ", "eu-west  ", "webhook"},
	)
	if err != nil {
		t.Fatalf("open incident: %v", err)
	}

	wantLabels := []string{"webhook", "eu-west"}
	if !slices.Equal(inc.Labels, wantLabels) {
		t.Fatalf("labels = %v, want %v", inc.Labels, wantLabels)
	}

	found, err := svc.SearchByLabel("  WEBHOOK ")
	if err != nil {
		t.Fatalf("search by label: %v", err)
	}
	if len(found) != 1 || found[0].ID != inc.ID {
		t.Fatalf("unexpected search results: %+v", found)
	}

	if _, err := svc.AddLabels(inc.ID, []string{"   "}); !errors.Is(err, model.ErrInvalidIncident) {
		t.Fatalf("expected ErrInvalidIncident for blank label, got %v", err)
	}

	mitigated, err := svc.Mitigate(inc.ID)
	if err != nil || mitigated.Status != model.StatusMitigated {
		t.Fatalf("mitigate failed: %+v, err=%v", mitigated, err)
	}

	closed, err := svc.Close(inc.ID)
	if err != nil || closed.Status != model.StatusClosed {
		t.Fatalf("close failed: %+v, err=%v", closed, err)
	}
}
