package webhook

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"evaltask/dispatcher"
)

func TestWebhookDispatchWithAndWithoutWindow(t *testing.T) {
	fixedNow := time.Date(2026, 7, 3, 9, 0, 0, 0, time.UTC)
	svc := dispatcher.NewService(func() time.Time { return fixedNow })
	adapter := NewAdapter(svc)

	post := func(payload Payload) *httptest.ResponseRecorder {
		raw, err := json.Marshal(payload)
		if err != nil {
			t.Fatalf("marshal payload: %v", err)
		}
		req := httptest.NewRequest(http.MethodPost, "/deliveries", bytes.NewReader(raw))
		rec := httptest.NewRecorder()
		adapter.HandleDelivery(rec, req)
		return rec
	}

	// Scheduled delivery with explicit window.
	res := post(Payload{
		OrderID:     "wh-100",
		Destination: "42 Harbor Rd",
		Priority:    "express",
		WindowStart: "2026-07-03T14:00:00Z",
		WindowEnd:   "2026-07-03T16:30:00Z",
	})
	if res.Code != http.StatusCreated {
		t.Fatalf("scheduled webhook status = %d, want 201: %s", res.Code, res.Body.String())
	}

	var scheduled dispatcher.DispatchRecord
	if err := json.NewDecoder(res.Body).Decode(&scheduled); err != nil {
		t.Fatalf("decode scheduled response: %v", err)
	}
	if scheduled.Mode != dispatcher.ModeScheduled || scheduled.Window == nil {
		t.Fatalf("expected scheduled window, got %+v", scheduled)
	}
	wantStart := time.Date(2026, 7, 3, 14, 0, 0, 0, time.UTC)
	wantEnd := time.Date(2026, 7, 3, 16, 30, 0, 0, time.UTC)
	if !scheduled.Window.Start.Equal(wantStart) || !scheduled.Window.End.Equal(wantEnd) {
		t.Fatalf("unexpected window bounds: got %+v, want [%s, %s)", scheduled.Window, wantStart.Format(time.RFC3339), wantEnd.Format(time.RFC3339))
	}

	// Unscheduled delivery with no window.
	res = post(Payload{
		OrderID:     "wh-101",
		Destination: "99 Elm St",
	})
	if res.Code != http.StatusCreated {
		t.Fatalf("flexible webhook status = %d, want 201: %s", res.Code, res.Body.String())
	}

	var flex dispatcher.DispatchRecord
	if err := json.NewDecoder(res.Body).Decode(&flex); err != nil {
		t.Fatalf("decode flexible response: %v", err)
	}
	if flex.Mode != dispatcher.ModeFlexible || flex.Window != nil {
		t.Fatalf("expected flexible dispatch with nil window, got %+v", flex)
	}

	// Partial window should fail validation with 400.
	res = post(Payload{
		OrderID:     "wh-102",
		Destination: "10 Pine St",
		WindowStart: "2026-07-03T14:00:00Z",
	})
	if res.Code != http.StatusBadRequest {
		t.Fatalf("partial window status = %d, want 400", res.Code)
	}
}
