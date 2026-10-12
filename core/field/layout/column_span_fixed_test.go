package layout

import (
	"reflect"
	"testing"

	"github.com/iridiumgo/iridium/core/context/ctxForm"
)

type columnSpanModel struct{}

// Fields set a fixed span with ColumnSpanFixed and layouts with ColumnsFixed,
// though both share ColumnSpan, ColumnSpanFn and ColumnSpanFull. Layouts have
// ColumnSpanFixed too; ColumnsFixed is its deprecated alias.
func TestLayoutsTakeColumnSpanFixedAsFieldsDo(t *testing.T) {
	ctx := &ctxForm.Field[columnSpanModel]{}
	byNewName := NewGridResolvable[columnSpanModel]("Details").ColumnSpanFixed(2).ColumnSpanMap.Get(ctx)
	byOldName := NewGridResolvable[columnSpanModel]("Details").ColumnsFixed(2).ColumnSpanMap.Get(ctx)
	if byNewName["md"] != 2 || !reflect.DeepEqual(byNewName, byOldName) {
		t.Errorf("ColumnSpanFixed(2) gave %v, ColumnsFixed(2) %v", byNewName, byOldName)
	}
}
