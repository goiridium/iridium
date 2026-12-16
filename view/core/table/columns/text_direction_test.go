package columns

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/table/column"
	"github.com/goiridium/iridium/core/table/column/columns"
)

// A cell's text took the page's direction, so a right-to-left panel put the
// parts of a date in reverse. The text has its own, unless the app sets one.
func TestCellTextKeepsItsOwnDirection(t *testing.T) {
	cell := column.Cell{ValueStr: "31 Jan 2020"}
	set := column.Cell{ValueStr: "31 Jan 2020", ComponentAttributeMap: templ.Attributes{"dir": "ltr"}}
	for name, test := range map[string]struct {
		component templ.Component
		want      string
	}{
		"text":                   {NewTextColumn(&columns.TextCell{Cell: cell}).Component(), `dir="auto"`},
		"text with a direction":  {NewTextColumn(&columns.TextCell{Cell: set}).Component(), `dir="ltr"`},
		"badge":                  {NewBadgeColumn(&columns.BadgeCell{Cell: cell}).Component(), `<span dir="auto">31 Jan 2020</span>`},
		"badge with a direction": {NewBadgeColumn(&columns.BadgeCell{Cell: set}).Component(), `dir="ltr"`},
	} {
		t.Run(name, func(t *testing.T) {
			var rendered bytes.Buffer
			if err := test.component.Render(context.Background(), &rendered); err != nil {
				t.Fatal(err)
			}
			if markup := rendered.String(); !strings.Contains(markup, test.want) {
				t.Errorf("want %s in %s", test.want, markup)
			} else if strings.Count(markup, "dir=") != 1 {
				t.Errorf("the text has more than one direction: %s", markup)
			}
		})
	}
}
