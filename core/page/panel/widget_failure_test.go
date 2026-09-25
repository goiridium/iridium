package panel

import (
	"bytes"
	"context"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/context/ctxWidget"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	formWidget "github.com/iridiumgo/iridium/core/widget/form"
	"github.com/iridiumgo/iridium/core/widget/stats"
)

type widgetFailureModel struct {
	ID   uint
	Name string
}

// A widget whose content cannot be resolved (here a form widget whose record
// store is down) came back as a typed-nil concrete. The page then called
// GetColumnSpan / Component on it and panicked, so one failing widget turned
// the whole page into a 500. Table widgets already degrade to the inline
// rendering error; every widget should.
func TestFailingWidgetRendersInlineErrorInsteadOfBreakingThePage(t *testing.T) {
	batch.RegisterUserType[widgetFailureModel]()

	failing := formWidget.NewFormWidgetResolvable("settings", form.NewForm[widgetFailureModel](nil).
		FillModel(func(*ctxForm.FormSubmit[widgetFailureModel]) (*widgetFailureModel, error) {
			return nil, errors.New("settings store offline")
		}).
		Schema(components.NewInputResolvable[widgetFailureModel, string]("Name")))

	for _, columns := range []map[string]int{nil, {"md": 2}} {
		page := NewCustomPanelPage("Reports", "/reports").
			HeaderWidgets(failing).
			FooterWidgets(failing).
			FooterColumns(columns)
		ctx := ctxPanel.NewPanelPageContext(httptest.NewRequest("GET", "/reports", nil), httptest.NewRecorder())

		var out bytes.Buffer
		func() {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("columns %v: a failing widget panicked the page: %v", columns, r)
				}
			}()
			resolved, err := resolveBasePanelPage(ctx, page.PanelPageResolvable)
			if err != nil {
				t.Fatalf("resolve page: %v", err)
			}
			for _, w := range append(resolved.HeaderWidgetsArr, resolved.FooterWidgetsArr...) {
				if len(columns) > 0 { // as panel_page.templ does
					_ = w.GetColumnSpan()
				}
				if err := w.Component().Render(context.Background(), &out); err != nil {
					t.Fatalf("render widget: %v", err)
				}
			}
		}()
		if got := strings.Count(out.String(), "error rendering this component"); got != 2 {
			t.Fatalf("columns %v: expected the inline rendering error for both widgets, got %q", columns, out.String())
		}
	}
}

// SetHidden / SetHiddenFn on a widget were resolved onto the concrete and then
// never read: the page rendered "hidden" widgets anyway (for example a widget
// meant only for administrators).
func TestHiddenWidgetsAreLeftOffThePage(t *testing.T) {
	visible := stats.NewStatsWidgetResolvable("visible")
	hidden := stats.NewStatsWidgetResolvable("hidden")
	hidden.SetHidden(true)
	hiddenForThisRequest := stats.NewStatsWidgetResolvable("conditional")
	hiddenForThisRequest.SetHiddenFn(func(*ctxWidget.Widget) bool { return true })

	page := NewCustomPanelPage("Reports", "/reports").
		HeaderWidgets(hidden, visible).
		FooterWidgets(hiddenForThisRequest).
		FooterColumns(map[string]int{"md": 2})
	ctx := ctxPanel.NewPanelPageContext(httptest.NewRequest("GET", "/reports", nil), httptest.NewRecorder())
	resolved, err := resolveBasePanelPage(ctx, page.PanelPageResolvable)
	if err != nil {
		t.Fatalf("resolve page: %v", err)
	}
	if len(resolved.HeaderWidgetsArr) != 1 || resolved.HeaderWidgetsArr[0].GetSlug() != visible.GetSlug() {
		t.Fatalf("header widgets = %d, want only the visible one", len(resolved.HeaderWidgetsArr))
	}
	if len(resolved.FooterWidgetsArr) != 0 {
		t.Fatalf("footer widgets = %d, want none (hidden by SetHiddenFn)", len(resolved.FooterWidgetsArr))
	}
}

// Widget.Component(w, r) renders a widget outside a page. A resolve failure
// there asserted - a panic whenever internal asserts are on - where every
// other request-time resolve failure logs and renders the inline error.
func TestWidgetComponentRendersInlineErrorWhenItCannotResolve(t *testing.T) {
	previous := config.Config.EnableInternalAsserts
	config.Config.EnableInternalAsserts = true
	t.Cleanup(func() { config.Config.EnableInternalAsserts = previous })
	batch.RegisterUserType[widgetFailureModel]()

	failing := formWidget.NewFormWidgetResolvable("settings", form.NewForm[widgetFailureModel](nil).
		FillModel(func(*ctxForm.FormSubmit[widgetFailureModel]) (*widgetFailureModel, error) {
			return nil, errors.New("settings store offline")
		}).
		Schema(components.NewInputResolvable[widgetFailureModel, string]("Name")))

	var out bytes.Buffer
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("Component(w, r) panicked: %v", r)
			}
		}()
		component := failing.Component(httptest.NewRecorder(), httptest.NewRequest("GET", "/settings", nil))
		if err := component.Render(context.Background(), &out); err != nil {
			t.Fatalf("render: %v", err)
		}
	}()
	if !strings.Contains(out.String(), "error rendering this component") {
		t.Fatalf("expected the inline rendering error, got %q", out.String())
	}
}
