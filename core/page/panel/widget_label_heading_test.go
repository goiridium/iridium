package panel_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxWidget"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/components"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page/panel"
	"github.com/goiridium/iridium/core/table"
	tableComponents "github.com/goiridium/iridium/core/table/column/components"
	"github.com/goiridium/iridium/core/widget"
	formWidget "github.com/goiridium/iridium/core/widget/form"
	"github.com/goiridium/iridium/core/widget/stats"
	tableWidget "github.com/goiridium/iridium/core/widget/table"
	"github.com/goiridium/iridium/network/wrapper"
)

// Label is on every widget, but only the chart showed it: a stats, table or
// form widget given a label rendered without it. Each now shows its label as
// a heading, once, and no heading when the label is empty.
func TestWidgetLabelsAreShownAsHeadings(t *testing.T) {
	defaults.RegisterDefaultViews()
	configureFormState(t)
	rows := []hiddenWidgetRecord{{ID: 1, Status: "open"}}

	for name, build := range map[string]func(label string) widget.IWidgetResolvable{
		"stats": func(label string) widget.IWidgetResolvable {
			return stats.NewStatsWidgetResolvable("sales").
				Stats(stats.NewStatResolvable("orders").Title("Orders").Description("3")).
				LabelFn(func(*ctxWidget.Widget) string { return label })
		},
		"table": func(label string) widget.IWidgetResolvable {
			return tableWidget.NewTableWidgetResolvable("orders", table.NewTable[hiddenWidgetRecord](slicedriver.NewSliceDriver(&rows, nil)).
				Columns(tableComponents.NewTextColumnResolvable[hiddenWidgetRecord]("Status"))).
				LabelFn(func(*ctxWidget.Widget) string { return label })
		},
		"form": func(label string) widget.IWidgetResolvable {
			return formWidget.NewFormWidgetResolvable("settings", form.NewForm[hiddenWidgetRecord](nil).
				Schema(components.NewInputResolvable[hiddenWidgetRecord, string]("Status"))).
				LabelFn(func(*ctxWidget.Widget) string { return label })
		},
	} {
		t.Run(name, func(t *testing.T) {
			for _, label := range []string{"Quarterly figures", ""} {
				page := panel.NewCustomPanelPage("Reports", "/reports").HeaderWidgets(build(label))
				page.CompileRoute("")
				mux := http.NewServeMux()
				page.RegisterRoutes(wrapper.NewGeneralMux(mux))
				response := httptest.NewRecorder()
				mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/reports", nil))
				if response.Code != http.StatusOK {
					t.Fatalf("status %d, want 200", response.Code)
				}
				body := response.Body.String()
				if label != "" && strings.Count(body, ">"+label+"</h2>") != 1 {
					t.Errorf("the page shows the label %q %d times as a heading, want once", label, strings.Count(body, ">"+label+"</h2>"))
				}
				if label == "" && strings.Contains(body, "ir-widget-heading") {
					t.Errorf("an empty label rendered a heading")
				}
			}
		})
	}
}
