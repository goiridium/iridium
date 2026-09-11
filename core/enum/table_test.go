package enum_test

import (
	"testing"

	"github.com/iridiumgo/iridium/core/enum"
)

// -----------------------------------------------------------------------
// SortIconDirection - String
// -----------------------------------------------------------------------

func TestSortIconDirection_String(t *testing.T) {
	t.Parallel()
	cases := []struct {
		dir  enum.SortIconDirection
		want string
	}{
		{enum.SortDirectionAscending, "asc"},
		{enum.SortDirectionDescending, "desc"},
		{enum.SortDirectionNone, ""},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(string(tc.dir)+"_string", func(t *testing.T) {
			t.Parallel()
			if got := tc.dir.String(); got != tc.want {
				t.Errorf("String(): got %q, want %q", got, tc.want)
			}
		})
	}
}

// -----------------------------------------------------------------------
// SortDirectionFromBool
// -----------------------------------------------------------------------

func TestSortDirectionFromBool(t *testing.T) {
	t.Parallel()

	t.Run("true yields ascending", func(t *testing.T) {
		t.Parallel()
		if got := enum.SortDirectionFromBool(true); got != enum.SortDirectionAscending {
			t.Errorf("got %q, want SortDirectionAscending", got)
		}
	})

	t.Run("false yields descending", func(t *testing.T) {
		t.Parallel()
		if got := enum.SortDirectionFromBool(false); got != enum.SortDirectionDescending {
			t.Errorf("got %q, want SortDirectionDescending", got)
		}
	})
}

// -----------------------------------------------------------------------
// SortDirectionFromKey
// -----------------------------------------------------------------------

func TestSortDirectionFromKey(t *testing.T) {
	t.Parallel()
	cases := []struct {
		key  string
		want enum.SortIconDirection
	}{
		{"asc", enum.SortDirectionAscending},
		{"desc", enum.SortDirectionDescending},
		{"", enum.SortDirectionNone},
		{"random", enum.SortDirectionNone},
		{"ASC", enum.SortDirectionNone},  // case-sensitive
		{"DESC", enum.SortDirectionNone}, // case-sensitive
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.key+"_key", func(t *testing.T) {
			t.Parallel()
			if got := enum.SortDirectionFromKey(tc.key); got != tc.want {
				t.Errorf("SortDirectionFromKey(%q): got %q, want %q", tc.key, got, tc.want)
			}
		})
	}
}
