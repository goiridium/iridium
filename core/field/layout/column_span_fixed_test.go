package layout

import (
	"testing"

	"github.com/iridiumgo/iridium/core/context/ctxForm"
)

type columnSpanModel struct{}

// Fields set a fixed span with ColumnSpanFixed and layouts with ColumnsFixed,
// though both share ColumnSpan, ColumnSpanFn and ColumnSpanFull. Layouts take
// ColumnSpanFixed as fields do.
func TestLayoutsTakeColumnSpanFixedAsFieldsDo(t *testing.T) {
	ctx := &ctxForm.Field[columnSpanModel]{}
	spans := NewGridResolvable[columnSpanModel]("Details").ColumnSpanFixed(2).ColumnSpanMap.Get(ctx)
	if spans["md"] != 2 {
		t.Errorf("ColumnSpanFixed(2) gave %v", spans)
	}
}
