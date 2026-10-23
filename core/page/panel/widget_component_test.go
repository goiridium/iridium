package panel_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/gorilla/sessions"
	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/context/ctxWidget"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/table"
	tableComponents "github.com/iridiumgo/iridium/core/table/column/components"
	"github.com/iridiumgo/iridium/core/widget/chart"
	formWidget "github.com/iridiumgo/iridium/core/widget/form"
	"github.com/iridiumgo/iridium/core/widget/stats"
	tableWidget "github.com/iridiumgo/iridium/core/widget/table"
)

// Component(w, r) renders a widget outside a page's widget list, for example
// inside a custom page's content. The stats widget returned an empty
// component there, and no widget type checked Hidden: a widget hidden from a
// user still rendered its data for them.
func TestWidgetComponentRendersForTheUsersItIsShownTo(t *testing.T) {
	defaults.RegisterDefaultViews()
	configureFormState(t)
	batch.RegisterTableViews[hiddenWidgetRecord]()
	hiddenFromGuests := func(ctx *ctxWidget.Widget) bool {
		return ctx.GetRequest().Header.Get("X-Role") != "admin"
	}
	rows := []hiddenWidgetRecord{{ID: 1, Status: "awaiting-pickup"}}

	for _, test := range []struct {
		name   string
		widget interface {
			Component(http.ResponseWriter, *http.Request) templ.Component
		}
		shows string
	}{
		{"stats", stats.NewStatsWidgetResolvable("visits").
			Stats(stats.NewStatResolvable("today").Title("Visits today").Description("42")).
			HiddenFn(hiddenFromGuests), "Visits today"},
		{"chart", chart.NewChartWidgetResolvable[*ctxWidget.Widget]("sales").
			Label("Monthly sales").
			HiddenFn(hiddenFromGuests), "Monthly sales"},
		{"table", tableWidget.NewTableWidgetResolvable("orders", table.NewTable[hiddenWidgetRecord](nil).
			Driver(slicedriver.NewSliceDriver(&rows, nil)).
			Columns(tableComponents.NewTextColumnResolvable[hiddenWidgetRecord]("Status"))).
			HiddenFn(hiddenFromGuests), "awaiting-pickup"},
		{"form", formWidget.NewFormWidgetResolvable("settings", form.NewForm[hiddenWidgetRecord](nil).
			Schema(components.NewInputResolvable[hiddenWidgetRecord, string]("Status").Label("Pickup status"))).
			HiddenFn(hiddenFromGuests), "Pickup status"},
	} {
		render := func(role string) string {
			request := httptest.NewRequest(http.MethodGet, "/dashboard", nil)
			request.Header.Set("X-Role", role)
			var out bytes.Buffer
			if err := test.widget.Component(httptest.NewRecorder(), request).Render(context.Background(), &out); err != nil {
				t.Fatalf("%s: render: %v", test.name, err)
			}
			return out.String()
		}
		if got := render("admin"); !strings.Contains(got, test.shows) {
			t.Errorf("%s: an admin sees %.200q, want it to contain %q", test.name, got, test.shows)
		}
		if got := render("guest"); strings.TrimSpace(got) != "" {
			t.Errorf("%s: the widget is hidden from guests, but it rendered %.200q", test.name, got)
		}
	}
}

// configureFormState sets the keys a form needs to seal its state.
func configureFormState(t *testing.T) {
	t.Helper()
	previousConfig, previousStore := config.Config, auth.Store
	t.Cleanup(func() { config.Config, auth.Store = previousConfig, previousStore })
	cfg := config.NewIridiumConfig()
	cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 32))
	cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x22}, 32))
	config.Config = cfg
	auth.Store = sessions.NewCookieStore(bytes.Repeat([]byte{0x33}, 32), bytes.Repeat([]byte{0x44}, 32))
}
