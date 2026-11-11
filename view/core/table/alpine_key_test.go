package table

import (
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/goiridium/iridium/core/context/ctxDriver"
	"github.com/goiridium/iridium/core/iridium/id"
	coretable "github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column"
	"github.com/goiridium/iridium/core/table/column/components"
)

// Column keys were hand-quoted into Alpine expressions, so a key with a quote
// ended the string early and the column's toggle broke.
func TestColumnKeysStayWholeInExpressions(t *testing.T) {
	col := components.NewTextColumnResolvable[struct{}]("O'Brien").Toggleable().Resolve(&ctxDriver.Column{})
	instance := &coretable.TableInstance{
		FEIDable: id.StaticFEIDable("events"),
		Columns:  []column.IColumnHeader{col},
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(renderTableComponent(t, NewTable(instance).ColumnVisibilityPopover())))
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	option := doc.Find(".ir-col-visibility-list [role=option]")
	if option.Length() != 1 {
		t.Fatalf("rendered %d column options", option.Length())
	}
	if got, _ := option.Attr("@click"); got != `toggleColumnVisibility("O'Brien")` {
		t.Errorf("@click = %s", got)
	}
}
