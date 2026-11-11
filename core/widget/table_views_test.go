package widget_test

import (
	"bytes"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/table"
	tableComponents "github.com/goiridium/iridium/core/table/column/components"
	tableWidget "github.com/goiridium/iridium/core/widget/table"
)

type unregisteredWidgetRecord struct {
	ID       uint
	Shipment string
}

// The table views are the same for every model and register with the default
// views. They were registered per model, so a table widget built from
// table.NewTable for a model without a table page rendered the missing-view
// error until the app registered the model's table views.
func TestTableWidgetOfAModelNothingRegisteredRenders(t *testing.T) {
	defaults.RegisterDefaultViews()
	rows := []unregisteredWidgetRecord{{ID: 1, Shipment: "shipment-on-its-way"}}
	shipments := tableWidget.NewTableWidgetResolvable("shipments", table.NewTable[unregisteredWidgetRecord](nil).
		Driver(slicedriver.NewSliceDriver(&rows, nil)).
		Columns(tableComponents.NewTextColumnResolvable[unregisteredWidgetRecord]("Shipment")))

	request := httptest.NewRequest("GET", "/shipments", nil)
	response := httptest.NewRecorder()
	var rendered bytes.Buffer
	if err := shipments.Component(response, request).Render(request.Context(), &rendered); err != nil {
		t.Fatalf("render: %v", err)
	}
	if markup := rendered.String(); !strings.Contains(markup, "shipment-on-its-way") {
		t.Fatalf("the widget did not render its table's rows: %.300s", markup)
	}
}
