package pages_test

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxwidget"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/core/widget"
	"github.com/goiridium/iridium/core/widget/formwidget"
	"github.com/goiridium/iridium/core/widget/stats"
	"github.com/goiridium/iridium/core/widget/tablewidget"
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
			return stats.New("sales").
				Stats(stats.NewStat("orders").Title("Orders").Description("3")).
				LabelFn(func(*ctxwidget.Widget) (string, error) { return label, nil })
		},
		"table": func(label string) widget.IWidgetResolvable {
			return tablewidget.New("orders", table.New[hiddenWidgetRecord](slicedriver.New(&rows, nil)).
				Columns(columns.NewText[hiddenWidgetRecord]("Status"))).
				LabelFn(func(*ctxwidget.Widget) (string, error) { return label, nil })
		},
		"form": func(label string) widget.IWidgetResolvable {
			return formwidget.New("settings", form.New[hiddenWidgetRecord](nil).
				Schema(fields.NewInput[hiddenWidgetRecord]("Status"))).
				LabelFn(func(*ctxwidget.Widget) (string, error) { return label, nil })
		},
	} {
		t.Run(name, func(t *testing.T) {
			for _, label := range []string{"Quarterly figures", ""} {
				page := pages.NewCustomPanelPage("Reports", "/reports").HeaderWidgets(build(label))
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
