package panel

import (
	"testing"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/enum"
)

func TestPanelPageVerticalPaddingModes(t *testing.T) {
	compact := NewCustomPanelPage("Compact", "/compact").CompactVerticalPadding()
	if got := compact.VerticalPaddingStr.Get(nil); got != enum.PageVerticalPaddingCompact {
		t.Fatalf("compact vertical padding = %q", got)
	}

	none := NewCustomPanelPage("None", "/none").NoVerticalPadding()
	if got := none.VerticalPaddingStr.Get(nil); got != enum.PageVerticalPaddingNone {
		t.Fatalf("no vertical padding = %q", got)
	}
}

func TestPanelPageBuildersStoreNativePageExtensions(t *testing.T) {
	header := templ.Raw(`<div data-custom-header>Header</div>`)
	custom := NewCustomPanelPage("Dashboard", "/dashboard").
		Attributes(templ.Attributes{"x-data": "dashboard"}).
		HeaderAttributes(templ.Attributes{"x-show": "visible"}).
		HeaderComponents(header)

	table := (&PanelTablePage[any]{
		PanelPageResolvable: NewPanelPage[*ctxPanel.PanelPage, any]("Table", "/table", traits.NewActionable()),
	}).Attributes(templ.Attributes{"data-page": "table"}).
		HeaderAttributes(templ.Attributes{"data-header": "table"}).
		HeaderComponents(header)

	form := (&PanelFormPage[any]{
		PanelPageResolvable: NewPanelPage[*ctxPanel.PanelPage, any]("Form", "/form", traits.NewActionable()),
	}).Attributes(templ.Attributes{"data-page": "form"}).
		HeaderAttributes(templ.Attributes{"data-header": "form"}).
		HeaderComponents(header)

	record := (&PanelFormRecordPage[any]{
		PanelPageResolvable: NewPanelPage[*ctxPanel.PanelPageRecord[any], any]("Record", "/record", traits.NewActionable()),
	}).Attributes(templ.Attributes{"data-page": "record"}).
		HeaderAttributes(templ.Attributes{"data-header": "record"}).
		HeaderComponents(header)

	if got := custom.AttributesObj["x-data"]; got != "dashboard" {
		t.Fatalf("custom page x-data = %v", got)
	}
	if got := custom.HeaderAttributesObj["x-show"]; got != "visible" {
		t.Fatalf("custom header x-show = %v", got)
	}
	if len(custom.HeaderComponentsArr) != 1 || custom.HeaderComponentsArr[0] == nil {
		t.Fatalf("custom header components = %#v", custom.HeaderComponentsArr)
	}
	for name, page := range map[string]*PanelPageResolvable[*ctxPanel.PanelPage, any]{
		"table": table.PanelPageResolvable,
		"form":  form.PanelPageResolvable,
	} {
		if page.AttributesObj["data-page"] != name || page.HeaderAttributesObj["data-header"] != name {
			t.Fatalf("%s page extensions were not stored", name)
		}
		if len(page.HeaderComponentsArr) != 1 || page.HeaderComponentsArr[0] == nil {
			t.Fatalf("%s header components = %#v", name, page.HeaderComponentsArr)
		}
	}
	if record.AttributesObj["data-page"] != "record" || record.HeaderAttributesObj["data-header"] != "record" {
		t.Fatal("record page extensions were not stored")
	}
	if len(record.HeaderComponentsArr) != 1 || record.HeaderComponentsArr[0] == nil {
		t.Fatalf("record header components = %#v", record.HeaderComponentsArr)
	}
}
