package validate

import (
	"errors"
	"slices"
	"testing"

	"evaltask/model"
)

func TestNormalizeLabel(t *testing.T) {
	got, err := NormalizeLabel("  API-Gateway  ")
	if err != nil {
		t.Fatalf("unexpected error for padded label: %v", err)
	}
	if got != "api-gateway" {
		t.Fatalf("got %q, want %q", got, "api-gateway")
	}

	for _, invalid := range []string{"", "   ", "\t\n", "has space", "bad/slash"} {
		if _, err := NormalizeLabel(invalid); !errors.Is(err, model.ErrInvalidIncident) {
			t.Fatalf("expected ErrInvalidIncident for %q, got %v", invalid, err)
		}
	}
}

func TestNormalizeLabelsDeduplicates(t *testing.T) {
	got, err := NormalizeLabels([]string{"  EU-West ", "eu-west", "Billing:v2  "})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	want := []string{"eu-west", "billing:v2"}
	if !slices.Equal(got, want) {
		t.Fatalf("got %v, want %v", got, want)
	}
}
