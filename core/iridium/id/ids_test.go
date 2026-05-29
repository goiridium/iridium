package id_test

import (
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/core/iridium/id"
)

func TestGetRandCmpId_NotEmpty(t *testing.T) {
	t.Parallel()
	got := id.GetRandCmpId()
	if got == "" {
		t.Error("GetRandCmpId should never return empty string")
	}
}

func TestGetRandCmpId_Unique(t *testing.T) {
	t.Parallel()
	seen := make(map[string]bool)
	for i := 0; i < 100; i++ {
		cid := id.GetRandCmpId()
		if seen[cid] {
			t.Errorf("duplicate ID generated: %q", cid)
			return
		}
		seen[cid] = true
	}
}

func TestGetRandCmpId_Length(t *testing.T) {
	t.Parallel()
	// Max total length = len("iridium-") + 24 = 32
	got := id.GetRandCmpId()
	if len(got) > 32 {
		t.Errorf("ID too long: len=%d, max=32, got %q", len(got), got)
	}
	if len(got) < len("iridium-")+1 {
		t.Errorf("ID too short: len=%d, got %q", len(got), got)
	}
}

func TestPrefixedCmpId_KeepsPrefix(t *testing.T) {
	t.Parallel()
	got := id.PrefixedCmpId("events")
	if !strings.HasPrefix(got, "events-") {
		t.Errorf("expected prefix %q, got %q", "events-", got)
	}
	// The shared prefix must match itself so SSE UpdateByFeIDPrefix("events")
	// (a DOM [id^="events"] match) catches every sibling.
	if !strings.HasPrefix(got, "events") {
		t.Errorf("id %q should match prefix scan for %q", got, "events")
	}
}

func TestPrefixedCmpId_UniquePerCall(t *testing.T) {
	t.Parallel()
	seen := make(map[string]bool)
	for i := 0; i < 100; i++ {
		cid := id.PrefixedCmpId("events")
		if seen[cid] {
			t.Errorf("duplicate prefixed ID generated: %q", cid)
			return
		}
		seen[cid] = true
	}
}

func TestPrefixedCmpId_EmptyPrefixFallsBack(t *testing.T) {
	t.Parallel()
	got := id.PrefixedCmpId("")
	if !strings.HasPrefix(got, "iridium-") {
		t.Errorf("empty prefix should fall back to GetRandCmpId, got %q", got)
	}
}
