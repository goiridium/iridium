package actions_test

import (
	"fmt"
	"github.com/goiridium/iridium/bootstrap/auth"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/tableactions"
)

type panelMenuAction = actions.MenuActionResolvable[*ctxpanel.PanelMenu, any]

func panelMenuItem(name string) *panelMenuAction {
	return actions.NewMenuAction[*ctxpanel.PanelMenu, any](name)
}

func panelMenuContext() *ctxpanel.PanelMenu {
	return &ctxpanel.PanelMenu{Context: ctxbase.NewContext(httptest.NewRequest(http.MethodGet, "/", nil), httptest.NewRecorder())}
}

func expectPanic(t *testing.T, want string, fn func()) {
	t.Helper()
	defer func() {
		recovered := recover()
		if recovered == nil {
			t.Fatalf("no panic, want one mentioning %q", want)
		}
		if message, _ := recovered.(string); !strings.Contains(message, want) {
			t.Fatalf("panic %v, want one mentioning %q", recovered, want)
		}
	}()
	fn()
}

func noop(*ctxpanel.PanelMenu) error { return nil }

// A submenu trigger only opens its submenu: giving it something to run as
// well, before or after Submenu, is a mistake caught at startup.
func TestSubmenuTriggerCannotAlsoAct(t *testing.T) {
	expectPanic(t, "Callback, URL or ModalForm", func() {
		panelMenuItem("theme").Callback(noop).Submenu(panelMenuItem("dark").Callback(noop))
	})
	expectPanic(t, "Callback, URL or ModalForm", func() {
		panelMenuItem("theme").URL("/theme").Submenu(panelMenuItem("dark").Callback(noop))
	})
	expectPanic(t, "can't also have a Callback", func() {
		panelMenuItem("theme").Submenu(panelMenuItem("dark").Callback(noop)).Callback(noop)
	})
	expectPanic(t, "can't also have a URL", func() {
		panelMenuItem("theme").Submenu(panelMenuItem("dark").Callback(noop)).URL("/theme")
	})
	expectPanic(t, "two items of its submenu", func() {
		panelMenuItem("theme").Submenu(panelMenuItem("Dark").Callback(noop), panelMenuItem("dark").Callback(noop))
	})
	expectPanic(t, "at least one item", func() {
		panelMenuItem("theme").Submenu()
	})
}

// A trigger shows the items its request may see, and is left out when it
// would open an empty submenu.
func TestSubmenuResolvesOnlyShownItems(t *testing.T) {
	ctx := panelMenuContext()
	trigger := panelMenuItem("theme").Label("Theme").Submenu(
		panelMenuItem("light").Label("Light").Callback(noop),
		panelMenuItem("dark").Label("Dark").Hidden().Callback(noop),
		panelMenuItem("more").Label("More").Submenu(
			panelMenuItem("contrast").Label("High contrast").Callback(noop),
		),
	)
	concrete := trigger.Resolve(ctx)
	if concrete == nil || !concrete.HasSubmenu() {
		t.Fatalf("resolved %+v, want a submenu trigger", concrete)
	}
	var labels []string
	for _, child := range concrete.Children {
		labels = append(labels, child.GetButtonBlock().GetLabel())
	}
	if strings.Join(labels, ",") != "Light,More" {
		t.Fatalf("submenu items %v, want Light and More (Dark is hidden)", labels)
	}
	if more := concrete.Children[1]; len(more.Children) != 1 || more.Children[0].GetButtonBlock().GetLabel() != "High contrast" {
		t.Fatalf("nested submenu %+v, want its one item", more)
	}

	empty := panelMenuItem("empty").Submenu(
		panelMenuItem("gone").Callback(noop).Authorize(auth.AllowWhen(func(*ctxpanel.PanelMenu) bool { return false })),
	)
	if resolved := empty.Resolve(ctx); resolved != nil {
		t.Fatalf("a trigger with no item shown resolved to %+v, want it left out", resolved)
	}
}

// An item's route is nested under its trigger's, so two submenus may both
// have an item of the same name, and refuses what its trigger refuses.
func TestSubmenuItemRoutesNestAndAnswerToTheTrigger(t *testing.T) {
	allowed := false
	ran := ""
	run := func(name string) func(*ctxpanel.PanelMenu) error {
		return func(*ctxpanel.PanelMenu) error {
			ran = name
			return nil
		}
	}
	menu := panelMenuItem("danger").
		Authorize(auth.AllowWhen(func(*ctxpanel.PanelMenu) bool { return allowed })).
		Submenu(
			panelMenuItem("delete").Callback(run("danger/delete")),
			panelMenuItem("deeper").Submenu(panelMenuItem("delete").Callback(run("danger/deeper/delete"))),
		)
	mux := serveActionRoutes(menu.GetActionable())
	paths := map[string]string{
		"danger/delete":        "/menu-actions/danger/menu-actions/delete",
		"danger/deeper/delete": "/menu-actions/danger/menu-actions/deeper/menu-actions/delete",
	}

	for _, path := range paths {
		ran = ""
		if response := serve(mux, http.MethodPost, path, nil); response.Code != http.StatusForbidden || ran != "" {
			t.Errorf("%s while the trigger's Authorize refuses: status %d, ran %q; want 403 and nothing run", path, response.Code, ran)
		}
	}

	allowed = true
	for name, path := range paths {
		ran = ""
		if response := serve(mux, http.MethodPost, path, nil); response.Code != http.StatusOK || ran != name {
			t.Errorf("%s: status %d, ran %q; want 200 and %q run", path, response.Code, ran, name)
		}
	}

	// Each button posts to the route its item was registered at.
	concrete := menu.Resolve(panelMenuContext())
	if concrete == nil {
		t.Fatal("the allowed trigger did not resolve")
	}
	if got := fmt.Sprint(concrete.Children[0].GetButtonBlock().GetAttributes()["hx-post"]); !strings.HasSuffix(got, paths["danger/delete"]) {
		t.Errorf("first item posts to %q, want %q", got, paths["danger/delete"])
	}
}

// A table's grouped actions give their submenu items the row's record: the
// table's driver reaches every level.
func TestTableSubmenuItemGetsTheRow(t *testing.T) {
	// An app registers these with its model; a menu action's route builds
	// its row context with the row action's factory.
	actions.RegisterActionResolvers[refundOrder]()
	orders := []refundOrder{{ID: 1, Note: "open"}, {ID: 2, Note: "locked"}}
	orderDriver := slicedriver.New(&orders, nil)
	var got *refundOrder
	item := func(name string) *actions.MenuActionResolvable[*ctxtable.TableRowAction[refundOrder], refundOrder] {
		return actions.NewMenuAction[*ctxtable.TableRowAction[refundOrder], refundOrder](name)
	}
	definition := table.New[refundOrder](orderDriver).GroupedActions(
		tableactions.NewRowGroupedActions[refundOrder]().MenuActions(
			item("status").
				Authorize(auth.AllowWhen(func(ctx *ctxtable.TableRowAction[refundOrder]) bool { return ctx.Model.Note != "locked" })).
				Submenu(item("close").Callback(func(ctx *ctxtable.TableRowAction[refundOrder]) error {
					got = ctx.Model
					return nil
				})),
		),
	)
	mux := serveActionRoutes(definition.Actionable)

	response := serve(mux, http.MethodPost, "/grouped-actions/1/menu-actions/status/menu-actions/close", nil)
	if response.Code != http.StatusOK || got == nil || got.ID != 1 {
		t.Fatalf("submenu item on row 1: status %d, body %q, record %+v; want 200 and record 1", response.Code, strings.TrimSpace(response.Body.String()), got)
	}
	got = nil
	response = serve(mux, http.MethodPost, "/grouped-actions/2/menu-actions/status/menu-actions/close", nil)
	if response.Code != http.StatusForbidden || got != nil {
		t.Fatalf("submenu item on a row its trigger refuses: status %d, record %+v; want 403 and not run", response.Code, got)
	}
}
