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

// A record without a picture, such as a user who never uploaded an avatar, had
// an <img src=""> in its cell, which browsers draw as a broken image.
func TestImageColumnWithoutImageIsEmpty(t *testing.T) {
	for _, c := range []struct {
		name        string
		path, value string
		attributes  templ.Attributes
		want        string
	}{
		{name: "no path and no value"},
		{name: "a value", value: "/ada.png", want: `src="/ada.png"`},
		{name: "a path", path: "/grace.png", value: "/ada.png", want: `src="/grace.png"`},
		{name: "a source the app binds", attributes: templ.Attributes{":src": "avatar"}, want: `:src="avatar"`},
	} {
		t.Run(c.name, func(t *testing.T) {
			cell := &columns.ImageCell{
				Cell:                    column.Cell{ValueStr: c.value, ComponentAttributeMap: c.attributes},
				ImageColumnCellConcrete: columns.ImageColumnCellConcrete{PathStr: c.path, AltPathStr: "Portrait"},
			}
			var rendered bytes.Buffer
			if err := NewImageColumn(cell).Component().Render(context.Background(), &rendered); err != nil {
				t.Fatalf("render: %v", err)
			}
			html := rendered.String()
			if !strings.Contains(html, "<td") {
				t.Fatalf("the cell is missing: %s", html)
			}
			if got, want := strings.Contains(html, "<img"), c.want != ""; got != want {
				t.Errorf("image shown: %v, want %v: %s", got, want, html)
			}
			if !strings.Contains(html, c.want) {
				t.Errorf("want %s in %s", c.want, html)
			}
		})
	}
}
