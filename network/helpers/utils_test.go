package helpers_test

import (
	"net/http/httptest"
	"testing"

	"github.com/iridiumgo/iridium/network/helpers"
)

// -----------------------------------------------------------------------
// WrapFilterName / UnWrapFilterName
// -----------------------------------------------------------------------

func TestWrapFilterName(t *testing.T) {
	t.Parallel()
	cases := []struct {
		input string
		want  string
	}{
		{"status", "filter[status]"},
		{"my-filter", "filter[my-filter]"},
		{"", "filter[]"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.input, func(t *testing.T) {
			t.Parallel()
			if got := helpers.WrapFilterName(tc.input); got != tc.want {
				t.Errorf("WrapFilterName(%q): got %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestUnWrapFilterName(t *testing.T) {
	t.Parallel()

	t.Run("valid filter name", func(t *testing.T) {
		t.Parallel()
		got, ok := helpers.UnWrapFilterName("filter[status]")
		if !ok {
			t.Fatal("expected ok=true")
		}
		if got != "status" {
			t.Errorf("got %q, want 'status'", got)
		}
	})

	t.Run("round-trip", func(t *testing.T) {
		t.Parallel()
		name := "my-filter"
		wrapped := helpers.WrapFilterName(name)
		got, ok := helpers.UnWrapFilterName(wrapped)
		if !ok {
			t.Fatalf("expected ok=true, got false for %q", wrapped)
		}
		if got != name {
			t.Errorf("round-trip: got %q, want %q", got, name)
		}
	})

	t.Run("too short returns false", func(t *testing.T) {
		t.Parallel()
		// "filter[" (no closing bracket) — length 7 is < len("filter[")+1=8
		_, ok := helpers.UnWrapFilterName("filter[")
		if ok {
			t.Error("expected ok=false for too-short input")
		}
	})

	t.Run("not a filter key returns false", func(t *testing.T) {
		t.Parallel()
		_, ok := helpers.UnWrapFilterName("page")
		if ok {
			t.Error("expected ok=false for non-filter key")
		}
	})
}

// -----------------------------------------------------------------------
// WrapSortName / UnWrapSortName
// -----------------------------------------------------------------------

func TestWrapSortName(t *testing.T) {
	t.Parallel()
	cases := []struct {
		input string
		want  string
	}{
		{"name", "sort[name]"},
		{"created_at", "sort[created_at]"},
		{"", "sort[]"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.input, func(t *testing.T) {
			t.Parallel()
			if got := helpers.WrapSortName(tc.input); got != tc.want {
				t.Errorf("WrapSortName(%q): got %q, want %q", tc.input, got, tc.want)
			}
		})
	}
}

func TestUnWrapSortName(t *testing.T) {
	t.Parallel()

	t.Run("valid sort name", func(t *testing.T) {
		t.Parallel()
		got, ok := helpers.UnWrapSortName("sort[created_at]")
		if !ok {
			t.Fatal("expected ok=true")
		}
		if got != "created_at" {
			t.Errorf("got %q, want 'created_at'", got)
		}
	})

	t.Run("round-trip", func(t *testing.T) {
		t.Parallel()
		name := "updated_at"
		wrapped := helpers.WrapSortName(name)
		got, ok := helpers.UnWrapSortName(wrapped)
		if !ok {
			t.Fatalf("expected ok=true, got false for %q", wrapped)
		}
		if got != name {
			t.Errorf("round-trip: got %q, want %q", got, name)
		}
	})

	t.Run("too short returns false", func(t *testing.T) {
		t.Parallel()
		// "sort[" (no closing bracket) — length 5 is < len("sort[")+1=6
		_, ok := helpers.UnWrapSortName("sort[")
		if ok {
			t.Error("expected ok=false for too-short input")
		}
	})

	t.Run("not a sort key returns false", func(t *testing.T) {
		t.Parallel()
		_, ok := helpers.UnWrapSortName("page")
		if ok {
			t.Error("expected ok=false for non-sort key")
		}
	})
}

// -----------------------------------------------------------------------
// GetFirstSegment
// -----------------------------------------------------------------------

func TestGetFirstSegment(t *testing.T) {
	t.Parallel()
	cases := []struct {
		pattern string
		want    string
	}{
		{"/admin/users", "admin"},
		{"/admin", "admin"},
		{"/", ""},
		{"/api/v1/resources", "api"},
	}
	for _, tc := range cases {
		tc := tc
		t.Run(tc.pattern, func(t *testing.T) {
			t.Parallel()
			req := httptest.NewRequest("GET", tc.pattern, nil)
			req.Pattern = tc.pattern
			got := helpers.GetFirstSegment(req)
			if got != tc.want {
				t.Errorf("GetFirstSegment(%q): got %q, want %q", tc.pattern, got, tc.want)
			}
		})
	}
}
