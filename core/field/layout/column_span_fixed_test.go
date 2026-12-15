package layout

import (
	"testing"

	"github.com/goiridium/iridium/core/context/ctxform"
)

type columnSpanModel struct{}

// Fields set a fixed span with ColumnSpanFixed and layouts with ColumnsFixed,
// though both share ColumnSpan, ColumnSpanFn and ColumnSpanFull. Layouts take
// ColumnSpanFixed as fields do.
func TestLayoutsTakeColumnSpanFixedAsFieldsDo(t *testing.T) {
	ctx := &ctxform.Field[columnSpanModel]{}
	spans := NewGrid[columnSpanModel]("Details").ColumnSpanFixed(2).ColumnSpanMap.Get(ctx)
	if spans["md"] != 2 {
		t.Errorf("ColumnSpanFixed(2) gave %v", spans)
	}
}

// ColumnSpanFull had no callback form. ColumnSpanFullFn spans the whole grid
// when its callback returns true, and one column otherwise.
func TestColumnSpanFullFnDecidesPerRequest(t *testing.T) {
	ctx := &ctxform.Field[columnSpanModel]{}
	when := func(full bool) func(*ctxform.Field[columnSpanModel]) (bool, error) {
		return func(*ctxform.Field[columnSpanModel]) (bool, error) { return full, nil }
	}
	if spans := NewGrid[columnSpanModel]("Details").ColumnSpanFullFn(when(true)).ColumnSpanMap.Get(ctx); spans == nil || len(spans) != 0 {
		t.Errorf("a full layout's span is %v, want the empty map its grid fills", spans)
	}
	if spans := NewGrid[columnSpanModel]("Details").ColumnSpanFullFn(when(false)).ColumnSpanMap.Get(ctx); spans != nil {
		t.Errorf("a layout that isn't full has span %v, want the default", spans)
	}
}
