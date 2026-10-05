package table

import (
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/iridium/id"
	coretable "github.com/iridiumgo/iridium/core/table"
	"github.com/iridiumgo/iridium/core/table/column"
	"github.com/iridiumgo/iridium/core/table/column/components"
)

// Column keys were hand-quoted into Alpine expressions, so a key with a quote
// ended the string early and the column's toggle broke.
func TestColumnKeysStayWholeInExpressions(t *testing.T) {
	col := components.NewTextColumnResolvable[struct{}]("O'Brien").Toggleable().Resolve(&ctxDriver.Column{})
	instance := &coretable.TableInstance[struct{}]{
		FEIDable: id.StaticFEIDable("events"),
		Columns:  []column.IColumnConcrete[struct{}]{col},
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
