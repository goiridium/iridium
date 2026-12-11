package form_test

import (
	"context"
	"net/url"
	"testing"
	"time"

	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/internal/apptest"
)

type timeListModel struct {
	ID       uint
	Times    []time.Time
	Pointers []*time.Time
}

// The time list decoders returned an empty list when the first value was
// empty, dropping every value after it. An empty value among others now keeps
// its place: the zero time, or nil for pointers.
func TestTimeListsKeepTheValuesAfterAnEmptyOne(t *testing.T) {
	want := time.Date(2026, 1, 2, 3, 4, 5, 0, apptest.Config().GetLocation())
	model, err := form.FormValuesToType[timeListModel](context.Background(), url.Values{
		"Times":    {"", "2026-01-02T03:04:05.000"},
		"Pointers": {"", "2026-01-02T03:04:05.000", ""},
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(model.Times) != 2 || !model.Times[0].IsZero() || !model.Times[1].Equal(want) {
		t.Errorf("Times = %v, want [zero time, %v]", model.Times, want)
	}
	if len(model.Pointers) != 3 || model.Pointers[0] != nil || model.Pointers[1] == nil || !model.Pointers[1].Equal(want) || model.Pointers[2] != nil {
		t.Errorf("Pointers = %v, want [nil, %v, nil]", model.Pointers, want)
	}

	model, err = form.FormValuesToType[timeListModel](context.Background(), url.Values{"Times": {""}, "Pointers": {""}})
	if err != nil {
		t.Fatal(err)
	}
	if len(model.Times) != 0 || len(model.Pointers) != 0 {
		t.Errorf("a lone empty value decoded to Times %v, Pointers %v; want no times", model.Times, model.Pointers)
	}
}
