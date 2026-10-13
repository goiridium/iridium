package components_test

import (
	"testing"

	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field/components"
)

type spanModel struct {
	ID   uint
	Name string
}

// ColumnSpanFull had no callback form. On a field, ColumnSpanFullFn spans the
// whole grid when its callback returns true, and one column otherwise.
func TestAFieldsColumnSpanFullFnDecidesPerRequest(t *testing.T) {
	ctx := &ctxForm.Field[spanModel]{}
	when := func(full bool) func(*ctxForm.Field[spanModel]) bool {
		return func(*ctxForm.Field[spanModel]) bool { return full }
	}
	if spans := components.NewInputResolvable[spanModel, string]("Name").ColumnSpanFullFn(when(true)).ColumnSpanMap.Get(ctx); spans == nil || len(spans) != 0 {
		t.Errorf("a full field's span is %v, want the empty map its grid fills", spans)
	}
	if spans := components.NewCustomResolvable[spanModel]("Name").ColumnSpanFullFn(when(false)).ColumnSpanMap.Get(ctx); spans != nil {
		t.Errorf("a custom field that isn't full has span %v, want the default", spans)
	}
}
