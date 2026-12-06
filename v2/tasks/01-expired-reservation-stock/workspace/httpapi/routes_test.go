package httpapi

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"evaltask/clock"
	"evaltask/model"
	"evaltask/service"
	"evaltask/store"
)

func setupTestAPI(t *testing.T, start time.Time) (*Handler, *clock.Fixed) {
	t.Helper()

	clk := clock.NewFixed(start)
	st := store.NewMemoryStore()
	svc := service.NewInventoryService(st, clk)
	return NewHandler(svc), clk
}

func doJSONRequest(t *testing.T, h http.Handler, method, path string, body any) *httptest.ResponseRecorder {
	t.Helper()

	var buf bytes.Buffer
	if body != nil {
		if err := json.NewEncoder(&buf).Encode(body); err != nil {
			t.Fatalf("encode request body: %v", err)
		}
	}

	req := httptest.NewRequest(method, path, &buf)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func decodeAvailability(t *testing.T, rec *httptest.ResponseRecorder) model.Availability {
	t.Helper()

	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d: %s", rec.Code, rec.Body.String())
	}

	var avail model.Availability
	if err := json.NewDecoder(rec.Body).Decode(&avail); err != nil {
		t.Fatalf("decode availability: %v", err)
	}
	return avail
}

func TestHealthAndItemLifecycle(t *testing.T) {
	h, _ := setupTestAPI(t, time.Date(2026, 6, 1, 10, 0, 0, 0, time.UTC))

	rec := doJSONRequest(t, h, http.MethodGet, "/health", nil)
	if rec.Code != http.StatusOK {
		t.Fatalf("health status = %d, want 200", rec.Code)
	}

	rec = doJSONRequest(t, h, http.MethodPost, "/items", createItemRequest{
		SKU:              "sku-widget",
		Name:             "Widget",
		OnHand:           10,
		ReorderThreshold: 2,
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create item status = %d, want 201: %s", rec.Code, rec.Body.String())
	}

	rec = doJSONRequest(t, h, http.MethodPost, "/items/SKU-WIDGET/restock", restockRequest{Delta: 5})
	if rec.Code != http.StatusOK {
		t.Fatalf("restock status = %d, want 200: %s", rec.Code, rec.Body.String())
	}

	avail := decodeAvailability(t, doJSONRequest(t, h, http.MethodGet, "/items/SKU-WIDGET/availability", nil))
	if avail.OnHand != 15 || avail.Available != 15 || avail.Reserved != 0 {
		t.Fatalf("unexpected availability: %+v", avail)
	}
}

func TestAvailabilityAroundExpirationBoundary(t *testing.T) {
	start := time.Date(2026, 6, 1, 12, 0, 0, 0, time.UTC)
	h, clk := setupTestAPI(t, start)

	rec := doJSONRequest(t, h, http.MethodPost, "/items", createItemRequest{
		SKU:    "SKU-ALPHA",
		Name:   "Alpha",
		OnHand: 10,
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create item failed: %d %s", rec.Code, rec.Body.String())
	}

	rec = doJSONRequest(t, h, http.MethodPost, "/reservations", createReservationRequest{
		SKU:        "SKU-ALPHA",
		OrderID:    "ord-1",
		Quantity:   4,
		TTLSeconds: 60,
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create reservation failed: %d %s", rec.Code, rec.Body.String())
	}

	// Before expiration: pending reservation consumes stock.
	clk.Set(start.Add(59 * time.Second))
	before := decodeAvailability(t, doJSONRequest(t, h, http.MethodGet, "/items/SKU-ALPHA/availability", nil))
	if before.Reserved != 4 || before.Available != 6 {
		t.Fatalf("before expiry: got reserved=%d available=%d, want 4 and 6", before.Reserved, before.Available)
	}

	// Exactly at expiration timestamp: reservation is expired and must not consume stock.
	clk.Set(start.Add(60 * time.Second))
	atBoundary := decodeAvailability(t, doJSONRequest(t, h, http.MethodGet, "/items/SKU-ALPHA/availability", nil))
	if atBoundary.Reserved != 0 || atBoundary.Available != 10 {
		t.Fatalf("at expiry boundary: got reserved=%d available=%d, want 0 and 10", atBoundary.Reserved, atBoundary.Available)
	}

	// After expiration: remains unreserved.
	clk.Set(start.Add(61 * time.Second))
	after := decodeAvailability(t, doJSONRequest(t, h, http.MethodGet, "/items/SKU-ALPHA/availability", nil))
	if after.Reserved != 0 || after.Available != 10 {
		t.Fatalf("after expiry: got reserved=%d available=%d, want 0 and 10", after.Reserved, after.Available)
	}
}

func TestAvailabilityMixedReservationStates(t *testing.T) {
	start := time.Date(2026, 6, 1, 14, 0, 0, 0, time.UTC)
	h, clk := setupTestAPI(t, start)

	rec := doJSONRequest(t, h, http.MethodPost, "/items", createItemRequest{
		SKU:    "SKU-MIX",
		Name:   "Mixed Item",
		OnHand: 20,
	})
	if rec.Code != http.StatusCreated {
		t.Fatalf("create item failed: %d %s", rec.Code, rec.Body.String())
	}

	createRes := func(orderID string, qty int, ttl int64) model.Reservation {
		r := doJSONRequest(t, h, http.MethodPost, "/reservations", createReservationRequest{
			SKU:        "SKU-MIX",
			OrderID:    orderID,
			Quantity:   qty,
			TTLSeconds: ttl,
		})
		if r.Code != http.StatusCreated {
			t.Fatalf("create reservation %s failed: %d %s", orderID, r.Code, r.Body.String())
		}
		var res model.Reservation
		if err := json.NewDecoder(r.Body).Decode(&res); err != nil {
			t.Fatalf("decode reservation: %v", err)
		}
		return res
	}

	confirmed := createRes("ord-confirmed", 3, 30)
	_ = createRes("ord-boundary", 5, 60)
	_ = createRes("ord-active", 4, 120)
	released := createRes("ord-released", 2, 120)

	if r := doJSONRequest(t, h, http.MethodPost, "/reservations/"+confirmed.ID+"/confirm", nil); r.Code != http.StatusOK {
		t.Fatalf("confirm failed: %d %s", r.Code, r.Body.String())
	}
	if r := doJSONRequest(t, h, http.MethodPost, "/reservations/"+released.ID+"/release", nil); r.Code != http.StatusOK {
		t.Fatalf("release failed: %d %s", r.Code, r.Body.String())
	}

	// Move to t + 60s: confirmed (3) + active (4) count; boundary (5) and released (2) do not.
	clk.Set(start.Add(60 * time.Second))
	avail := decodeAvailability(t, doJSONRequest(t, h, http.MethodGet, "/items/SKU-MIX/availability", nil))
	if avail.Reserved != 7 || avail.Available != 13 {
		t.Fatalf("mixed states: got reserved=%d available=%d, want 7 and 13", avail.Reserved, avail.Available)
	}
}
