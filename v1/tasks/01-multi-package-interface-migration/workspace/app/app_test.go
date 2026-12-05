package app

import (
	"testing"

	"evaltask/store"
)

var _ interface {
	Get(string) (string, bool)
} = store.Store(nil)

func TestReadSetting(t *testing.T) {
	if got := ReadSetting(map[string]string{"mode": "fast"}, "mode"); got != "fast" {
		t.Fatalf("got %q, want fast", got)
	}
}
