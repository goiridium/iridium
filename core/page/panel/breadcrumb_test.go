package panel

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/core/panel"
	"github.com/iridiumgo/iridium/core/resource"
)

type breadcrumbTestModel struct{}

func newBreadcrumbTestContext(t *testing.T, pnl *panel.Panel, path string) *ctxPanel.PanelPage {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, path, nil)
	ctx := req.Context()
	ctx = context.WithValue(ctx, ctxkeys.Panel, pnl)
	ctx = context.WithValue(ctx, ctxkeys.PanelPath, "/admin")
	return ctxPanel.NewPanelPageContext(req.WithContext(ctx), httptest.NewRecorder())
}

func resolveCrumbs(t *testing.T, p *CustomPanelPage, ctx *ctxPanel.PanelPage) []Breadcrumb {
	t.Helper()
	concrete := p.PanelPageResolvable.Resolve(ctx)
	if concrete == nil {
		t.Fatal("expected non-nil PanelPageConcrete")
	}
	return concrete.BreadcrumbsArr
}

func assertCrumbs(t *testing.T, got []Breadcrumb, want ...Breadcrumb) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("expected %d crumbs, got %d: %+v", len(want), len(got), got)
	}
	for i, w := range want {
		if got[i].Name != w.Name || got[i].URL != w.URL {
			t.Errorf("crumb %d = %+v, want %+v", i, got[i], w)
		}
	}
}

func TestBreadcrumbsDisabledByDefault(t *testing.T) {
	pnl := panel.NewPanel(http.NewServeMux())
	p := NewCustomPanelPage("Dashboard", "dashboard")
	ctx := newBreadcrumbTestContext(t, pnl, "/admin/dashboard")

	if got := resolveCrumbs(t, p, ctx); len(got) != 0 {
		t.Fatalf("expected no crumbs without HasBreadcrumbs, got %+v", got)
	}
}

func TestBreadcrumbsExplicitOverrideDerivedTrail(t *testing.T) {
	pnl := panel.NewPanel(http.NewServeMux())
	p := NewCustomPanelPage("View Appointment", "/{id}/view").
		HasBreadcrumbs().
		Breadcrumbs(
			NewBreadcrumb("Appointments", "/admin/appointments"),
			NewBreadcrumb("View Appointment", ""),
		)
	ctx := newBreadcrumbTestContext(t, pnl, "/admin/appointments/5/view")

	assertCrumbs(t, resolveCrumbs(t, p, ctx),
		Breadcrumb{Name: "Appointments", URL: "/admin/appointments"},
		Breadcrumb{Name: "View Appointment"},
	)
}

func TestBreadcrumbsFnResolvesPerRequest(t *testing.T) {
	pnl := panel.NewPanel(http.NewServeMux())
	p := NewCustomPanelPage("View Appointment", "/{id}/view").
		HasBreadcrumbs().
		BreadcrumbsFn(func(ctx *ctxPanel.PanelPage) []Breadcrumb {
			return []Breadcrumb{
				*NewBreadcrumb("Custom", "/custom"),
				*NewBreadcrumb("Fn Crumb", ""),
			}
		})
	ctx := newBreadcrumbTestContext(t, pnl, "/admin/appointments/5/view")

	assertCrumbs(t, resolveCrumbs(t, p, ctx),
		Breadcrumb{Name: "Custom", URL: "/custom"},
		Breadcrumb{Name: "Fn Crumb"},
	)
}

func TestBreadcrumbsDeriveFromResource(t *testing.T) {
	mux := http.NewServeMux()
	pnl := panel.NewPanel(mux).ID("admin").Path("admin")
	list := NewCustomPanelPage("Appointments", "")
	view := NewCustomPanelPage("View Appointment", "/{id}/view").HasBreadcrumbs()
	res := resource.NewResource[breadcrumbTestModel]("Appointments").Pages(list, view)
	pnl.PanelItems(res)

	ctx := newBreadcrumbTestContext(t, pnl, "/admin/appointments/5/view")
	ctx.GetRequest().SetPathValue("id", "5")
	assertCrumbs(t, resolveCrumbs(t, view, ctx),
		Breadcrumb{Name: "Admin", URL: "/admin"},
		Breadcrumb{Name: "Appointments", URL: "/admin/appointments"},
		Breadcrumb{Name: "View Appointment"},
	)
}

func TestBreadcrumbsDeriveDeduplicatesResourceTitledListPage(t *testing.T) {
	mux := http.NewServeMux()
	pnl := panel.NewPanel(mux).ID("admin").Path("admin")
	list := NewCustomPanelPage("Appointments", "").Title("Appointments").HasBreadcrumbs()
	res := resource.NewResource[breadcrumbTestModel]("Appointments").Pages(list)
	pnl.PanelItems(res)

	ctx := newBreadcrumbTestContext(t, pnl, "/admin/appointments")
	assertCrumbs(t, resolveCrumbs(t, list, ctx),
		Breadcrumb{Name: "Admin", URL: "/admin"},
		Breadcrumb{Name: "Appointments", URL: "/admin/appointments"},
	)
}

func TestBreadcrumbsDeriveFromParentTab(t *testing.T) {
	mux := http.NewServeMux()
	pnl := panel.NewPanel(mux).ID("admin").Path("admin")
	parent := NewCustomPanelPage("Settings", "settings")
	child := NewCustomPanelPage("Profile", "/{id}/profile").HasBreadcrumbs()
	parent.SubPages(child)
	pnl.PanelItems(parent)

	ctx := newBreadcrumbTestContext(t, pnl, "/admin/settings/5/profile")
	ctx.GetRequest().SetPathValue("id", "5")
	assertCrumbs(t, resolveCrumbs(t, child, ctx),
		Breadcrumb{Name: "Admin", URL: "/admin"},
		Breadcrumb{Name: "Settings", URL: "/admin/settings"},
		Breadcrumb{Name: "Profile"},
	)
}

func TestBreadcrumbsDeriveFallsBackToHomeAndTitle(t *testing.T) {
	mux := http.NewServeMux()
	pnl := panel.NewPanel(mux).ID("admin").Path("admin")
	p := NewCustomPanelPage("Dashboard", "dashboard").HasBreadcrumbs().Title("Dashboard")
	pnl.PanelItems(p)

	ctx := newBreadcrumbTestContext(t, pnl, "/admin/dashboard")
	assertCrumbs(t, resolveCrumbs(t, p, ctx),
		Breadcrumb{Name: "Admin", URL: "/admin"},
		Breadcrumb{Name: "Dashboard"},
	)
}

func setDefaultBreadcrumbs(t *testing.T, enabled bool) {
	t.Helper()
	old := config.Config.DefaultHasBreadcrumbs
	config.Config.DefaultHasBreadcrumbs = enabled
	t.Cleanup(func() { config.Config.DefaultHasBreadcrumbs = old })
}

func TestBreadcrumbsGlobalDefaultAppliesWithoutPageFlag(t *testing.T) {
	setDefaultBreadcrumbs(t, true)

	mux := http.NewServeMux()
	pnl := panel.NewPanel(mux).ID("admin").Path("admin")
	p := NewCustomPanelPage("Dashboard", "dashboard").Title("Dashboard")
	pnl.PanelItems(p)

	ctx := newBreadcrumbTestContext(t, pnl, "/admin/dashboard")
	assertCrumbs(t, resolveCrumbs(t, p, ctx),
		Breadcrumb{Name: "Admin", URL: "/admin"},
		Breadcrumb{Name: "Dashboard"},
	)
}

func TestBreadcrumbsGlobalDefaultAppliesToResourcePages(t *testing.T) {
	setDefaultBreadcrumbs(t, true)

	mux := http.NewServeMux()
	pnl := panel.NewPanel(mux).ID("admin").Path("admin")
	list := NewCustomPanelPage("Appointments", "")
	view := NewCustomPanelPage("View Appointment", "/{id}/view")
	res := resource.NewResource[breadcrumbTestModel]("Appointments").Pages(list, view)
	pnl.PanelItems(res)

	ctx := newBreadcrumbTestContext(t, pnl, "/admin/appointments/5/view")
	ctx.GetRequest().SetPathValue("id", "5")
	assertCrumbs(t, resolveCrumbs(t, view, ctx),
		Breadcrumb{Name: "Admin", URL: "/admin"},
		Breadcrumb{Name: "Appointments", URL: "/admin/appointments"},
		Breadcrumb{Name: "View Appointment"},
	)
}

func TestBreadcrumbsNoBreadcrumbsOptsOutOfGlobalDefault(t *testing.T) {
	setDefaultBreadcrumbs(t, true)

	mux := http.NewServeMux()
	pnl := panel.NewPanel(mux).ID("admin").Path("admin")
	p := NewCustomPanelPage("Dashboard", "dashboard").Title("Dashboard").NoBreadcrumbs()
	pnl.PanelItems(p)

	ctx := newBreadcrumbTestContext(t, pnl, "/admin/dashboard")
	if got := resolveCrumbs(t, p, ctx); len(got) != 0 {
		t.Fatalf("expected NoBreadcrumbs to opt out of the global default, got %+v", got)
	}
}

func TestBreadcrumbsHasBreadcrumbsOverridesGlobalDefaultOff(t *testing.T) {
	setDefaultBreadcrumbs(t, false)

	mux := http.NewServeMux()
	pnl := panel.NewPanel(mux).ID("admin").Path("admin")
	p := NewCustomPanelPage("Dashboard", "dashboard").HasBreadcrumbs().Title("Dashboard")
	pnl.PanelItems(p)

	ctx := newBreadcrumbTestContext(t, pnl, "/admin/dashboard")
	assertCrumbs(t, resolveCrumbs(t, p, ctx),
		Breadcrumb{Name: "Admin", URL: "/admin"},
		Breadcrumb{Name: "Dashboard"},
	)
}
