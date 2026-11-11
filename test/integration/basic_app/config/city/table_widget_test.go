package city

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	widgetTable "github.com/goiridium/iridium/core/widget/table"
	"gorm.io/gorm"
)

// A table widget built from the generated Table helper renders: the helper
// registers the model's table views, which the model's init doesn't. Nothing
// else in this package registers them.
func TestTableWidgetBuiltFromTheTableHelperRenders(t *testing.T) {
	defaults.RegisterDefaultViews()
	rows := []City{{Model: gorm.Model{ID: 1}, Name: "Lisbon"}}
	widget := widgetTable.NewTableWidgetResolvable("cities",
		Table(slicedriver.NewSliceDriver(&rows, nil)).Columns(TextColumn("Name")))

	var out bytes.Buffer
	request := httptest.NewRequest(http.MethodGet, "/dashboard", nil)
	if err := widget.Component(httptest.NewRecorder(), request).Render(context.Background(), &out); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(out.String(), "Lisbon") {
		t.Fatalf("the widget rendered %.300q, want the row", out.String())
	}
}
