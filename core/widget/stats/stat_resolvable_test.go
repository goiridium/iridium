package stats

import (
	"testing"

	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/core/context/ctxWidget"
)

// nilCtx is a zero-value widget context sufficient for testing static values.
var nilCtx = (*ctxWidget.Widget)(nil)

// -----------------------------------------------------------------------
// StatResolvable — static setters
// -----------------------------------------------------------------------

func TestStatResolvable_Title_Static(t *testing.T) {
	s := NewStatResolvable("test").Title("My Title")
	if got := s.TitleStr.Get(nilCtx); got != "My Title" {
		t.Errorf("expected %q, got %q", "My Title", got)
	}
}

func TestStatResolvable_TitleFn(t *testing.T) {
	called := false
	s := NewStatResolvable("test").TitleFn(func(_ *ctxWidget.Widget) string {
		called = true
		return "Dynamic Title"
	})
	got := s.TitleStr.Get(nilCtx)
	if got != "Dynamic Title" {
		t.Errorf("expected %q, got %q", "Dynamic Title", got)
	}
	if !called {
		t.Error("expected TitleFn callback to be invoked")
	}
}

func TestStatResolvable_Description_Static(t *testing.T) {
	s := NewStatResolvable("test").Description("42")
	if got := s.DescriptionStr.Get(nilCtx); got != "42" {
		t.Errorf("expected %q, got %q", "42", got)
	}
}

func TestStatResolvable_DescriptionFn(t *testing.T) {
	s := NewStatResolvable("test").DescriptionFn(func(_ *ctxWidget.Widget) string {
		return "computed"
	})
	if got := s.DescriptionStr.Get(nilCtx); got != "computed" {
		t.Errorf("expected %q, got %q", "computed", got)
	}
}

func TestStatResolvable_Icon_Static(t *testing.T) {
	ico := &icon.Icon{}
	s := NewStatResolvable("test").Icon(ico)
	if got := s.IconObj.Get(nilCtx); got != ico {
		t.Errorf("expected icon pointer %p, got %p", ico, got)
	}
}

func TestStatResolvable_IconFn(t *testing.T) {
	ico := &icon.Icon{}
	s := NewStatResolvable("test").IconFn(func(_ *ctxWidget.Widget) *icon.Icon {
		return ico
	})
	if got := s.IconObj.Get(nilCtx); got != ico {
		t.Errorf("expected icon pointer %p, got %p", ico, got)
	}
}

func TestStatResolvable_Name(t *testing.T) {
	s := NewStatResolvable("city_count")
	if s.Name != "city_count" {
		t.Errorf("expected name %q, got %q", "city_count", s.Name)
	}
}

// -----------------------------------------------------------------------
// StatResolvable — chaining
// -----------------------------------------------------------------------

func TestStatResolvable_Chaining(t *testing.T) {
	ico := &icon.Icon{}
	s := NewStatResolvable("chain").
		Title("T").
		Description("D").
		Icon(ico)

	if s.TitleStr.Get(nilCtx) != "T" {
		t.Error("chained Title not set")
	}
	if s.DescriptionStr.Get(nilCtx) != "D" {
		t.Error("chained Description not set")
	}
	if s.IconObj.Get(nilCtx) != ico {
		t.Error("chained Icon not set")
	}
}

// -----------------------------------------------------------------------
// StatsWidgetResolvable — Stats() / StatsArr
// -----------------------------------------------------------------------

func TestStatsWidgetResolvable_Stats(t *testing.T) {
	w := NewStatsWidgetResolvable("/stats").Stats(
		*NewStatResolvable("a").Title("Alpha"),
		*NewStatResolvable("b").Title("Beta"),
	)

	if len(w.StatsArr) != 2 {
		t.Fatalf("expected 2 stats, got %d", len(w.StatsArr))
	}
	if w.StatsArr[0].Name != "a" {
		t.Errorf("expected first stat name %q, got %q", "a", w.StatsArr[0].Name)
	}
	if w.StatsArr[1].TitleStr.Get(nilCtx) != "Beta" {
		t.Errorf("expected second stat title %q, got %q", "Beta", w.StatsArr[1].TitleStr.Get(nilCtx))
	}
}

func TestStatsWidgetResolvable_EmptyStats(t *testing.T) {
	w := NewStatsWidgetResolvable("/empty")
	if len(w.StatsArr) != 0 {
		t.Errorf("expected empty StatsArr, got %d entries", len(w.StatsArr))
	}
}

func TestStatsWidgetResolvable_Slug(t *testing.T) {
	w := NewStatsWidgetResolvable("/my-slug")
	if w.Slug != "/my-slug" {
		t.Errorf("expected slug %q, got %q", "/my-slug", w.Slug)
	}
}
