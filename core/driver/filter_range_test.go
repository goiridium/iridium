package driver

import "testing"

// A range time filter posts its two dates as two values; Range reads them,
// and still splits the "from to to" text older links carry.
func TestFilterRange(t *testing.T) {
	for name, tc := range map[string]struct {
		values   []string
		from, to string
		ok       bool
	}{
		"two dates":         {values: []string{"2026-01-01", "2026-01-31"}, from: "2026-01-01", to: "2026-01-31", ok: true},
		"an older link":     {values: []string{"2026-01-01 to 2026-01-31"}, from: "2026-01-01", to: "2026-01-31", ok: true},
		"one date":          {values: []string{"2026-01-15"}, from: "2026-01-15", to: "2026-01-15", ok: true},
		"blank values":      {values: []string{" ", "2026-01-15", ""}, from: "2026-01-15", to: "2026-01-15", ok: true},
		"no value":          {values: nil},
		"more than a range": {values: []string{"2026-01-01", "2026-01-02", "2026-01-03"}},
	} {
		from, to, ok := Filter{Name: "CreatedAt", Values: tc.values}.Range()
		if from != tc.from || to != tc.to || ok != tc.ok {
			t.Errorf("%s: Range() = %q, %q, %v; want %q, %q, %v", name, from, to, ok, tc.from, tc.to, tc.ok)
		}
	}
}
