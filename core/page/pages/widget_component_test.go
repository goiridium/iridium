package pages_test

import (
	"bytes"
	"context"
	"encoding/base64"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/context/ctxwidget"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/core/widget/chart"
	"github.com/goiridium/iridium/core/widget/formwidget"
	"github.com/goiridium/iridium/core/widget/stats"
	"github.com/goiridium/iridium/core/widget/tablewidget"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/gorilla/sessions"
)

// Component(w, r) renders a widget outside a page's widget list, for example
// inside a custom page's content. The stats widget returned an empty
// component there, and no widget type checked Hidden: a widget hidden from a
// user still rendered its data for them.
func TestWidgetComponentRendersForTheUsersItIsShownTo(t *testing.T) {
	defaults.RegisterDefaultViews()
	configureFormState(t)
	hiddenFromGuests := func(ctx *ctxwidget.Widget) bool {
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
		{"stats", stats.New("visits").
			Stats(stats.NewStat("today").Title("Visits today").Description("42")).
			HiddenFn(hiddenFromGuests), "Visits today"},
		{"chart", chart.New[*ctxwidget.Widget]("sales").
			Label("Monthly sales").
			HiddenFn(hiddenFromGuests), "Monthly sales"},
		{"table", tablewidget.New("orders", table.New[hiddenWidgetRecord](nil).
			Driver(slicedriver.New(&rows, nil)).
			Columns(columns.NewText[hiddenWidgetRecord]("Status"))).
			HiddenFn(hiddenFromGuests), "awaiting-pickup"},
		{"form", formwidget.New("settings", form.New[hiddenWidgetRecord](nil).
			Schema(fields.NewInput[hiddenWidgetRecord]("Status").Label("Pickup status"))).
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
	previousConfig, previousStore := apptest.Config(), auth.Store
	t.Cleanup(func() { apptest.SetConfig(previousConfig); auth.Store = previousStore })
	cfg := config.New()
	cfg.AppKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x11}, 32))
	cfg.AppEncryptionKey = base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{0x22}, 32))
	apptest.SetConfig(cfg)
	auth.Store = sessions.NewCookieStore(bytes.Repeat([]byte{0x33}, 32), bytes.Repeat([]byte{0x44}, 32))
}
