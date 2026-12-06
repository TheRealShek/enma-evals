package batch

import (
	"errors"
	"testing"
	"time"

	"evaltask/dispatcher"
	"evaltask/domain"
)

func TestImporterDispatchWithMixedWindows(t *testing.T) {
	fixedNow := time.Date(2026, 7, 4, 8, 0, 0, 0, time.UTC)
	svc := dispatcher.NewService(func() time.Time { return fixedNow })
	importer := NewImporter(svc)

	start := time.Date(2026, 7, 4, 10, 0, 0, 0, time.UTC)
	end := time.Date(2026, 7, 4, 12, 0, 0, 0, time.UTC)

	records, err := importer.ImportRows([]Row{
		{
			OrderID:     "bat-1",
			Address:     "12 River Rd",
			Express:     true,
			WindowStart: &start,
			WindowEnd:   &end,
		},
		{
			OrderID: "bat-2",
			Address: "REMOTE Outpost 7",
		},
	})
	if err != nil {
		t.Fatalf("import valid rows: %v", err)
	}
	if len(records) != 2 {
		t.Fatalf("got %d records, want 2", len(records))
	}

	if records[0].Mode != dispatcher.ModeScheduled || records[0].Window == nil {
		t.Fatalf("row 0 expected scheduled window, got %+v", records[0])
	}
	if !records[0].Window.Start.Equal(start) || !records[0].Window.End.Equal(end) {
		t.Fatalf("row 0 unexpected window bounds: %+v", records[0].Window)
	}

	if records[1].Mode != dispatcher.ModeFlexible || records[1].Window != nil {
		t.Fatalf("row 1 expected flexible mode with nil window, got %+v", records[1])
	}
	if records[1].Carrier != "regional-freight" {
		t.Fatalf("row 1 carrier = %q, want regional-freight", records[1].Carrier)
	}

	// Inverted window must return ErrInvalidWindow.
	_, err = importer.ImportRows([]Row{
		{
			OrderID:     "bat-bad",
			Address:     "55 Market St",
			WindowStart: &end,
			WindowEnd:   &start,
		},
	})
	if !errors.Is(err, domain.ErrInvalidWindow) {
		t.Fatalf("expected ErrInvalidWindow, got %v", err)
	}
}
