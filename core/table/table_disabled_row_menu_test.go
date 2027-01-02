package table_test

import (
	"errors"
	"html"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/core/table/tableactions"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/network/wrapper"
)

// A row's menu whose button was disabled opened all the same, from a click on
// the greyed button (which reaches the element around it) or a right-click, and
// its actions ran for anyone who asked.
func TestADisabledRowMenuStaysShutAndRefusesItsActions(t *testing.T) {
	defaults.RegisterDefaultViews()
	actions.RegisterActionResolvers[renderedTableModel]()
	previous := apptest.Config()
	t.Cleanup(func() { apptest.SetConfig(previous) })
	apptest.SetConfig(apptest.Keyed(config.New()))
	type rowMenu = tableactions.RowGroupedActionsResolvable[renderedTableModel]
	type rowContext = *ctxtable.TableRowAction[renderedTableModel]
	item := actions.NewMenuAction[rowContext, renderedTableModel]
	run := func(rowContext) error { return nil }

	for _, test := range []struct {
		name    string
		disable func(menu *rowMenu)
		// The answer of the actions on rows 1 and 2.
		want [2]int
	}{
		{"enabled", func(*rowMenu) {}, [2]int{http.StatusOK, http.StatusOK}},
		{"disabled", func(menu *rowMenu) { menu.TriggerDisabled(true) }, [2]int{http.StatusForbidden, http.StatusForbidden}},
		{"disabled for row 2", func(menu *rowMenu) {
			menu.TriggerDisabledFn(func(ctx rowContext) (bool, error) { return ctx.Model.ID == 2, nil })
		}, [2]int{http.StatusOK, http.StatusForbidden}},
		{"a check that fails", func(menu *rowMenu) {
			menu.TriggerDisabledFn(func(rowContext) (bool, error) { return false, errors.New("no answer") })
		}, [2]int{http.StatusInternalServerError, http.StatusInternalServerError}},
	} {
		t.Run(test.name, func(t *testing.T) {
			rows := []renderedTableModel{{ID: 1, Status: "shipped"}, {ID: 2, Status: "pending"}}
			d := slicedriver.New(&rows, nil)
			menu := tableactions.NewRowGroupedActions[renderedTableModel]().MenuActions(
				item("pin").Callback(run),
				item("status").Submenu(item("live").Callback(run)),
				item("rename").ModalForm(form.New[renderedTableModel](d).Operation("edit").
					Schema(fields.NewInput[renderedTableModel]("Status"))),
				item("secret").Callback(run).
					Authorize(func(rowContext) (auth.Response, error) { return auth.DenyAsNotFound(), nil }),
			)
			definition := table.New[renderedTableModel](d).ID("events").
				Columns(columns.NewText[renderedTableModel]("Status")).
				RightClickContextMenu().
				GroupedActions(menu)
			// Whether it is called before or after GroupedActions doesn't matter.
			test.disable(menu)

			mux := http.NewServeMux()
			definition.Actionable.Execute(wrapper.NewGeneralMux(mux))
			table.NewTableResolvable("/events", definition).RegisterRoutes(wrapper.NewGeneralMux(mux))
			serve := func(method, target string) *httptest.ResponseRecorder {
				recorder := httptest.NewRecorder()
				mux.ServeHTTP(recorder, httptest.NewRequest(method, target, nil))
				return recorder
			}

			for i, want := range test.want {
				beneath := "/grouped-actions/" + strconv.Itoa(i+1) + "/menu-actions/"
				for target, method := range map[string]string{
					beneath + "pin":                      http.MethodPost,
					beneath + "status/menu-actions/live": http.MethodPost,
					beneath + "rename/modal/form":        http.MethodGet,
				} {
					if response := serve(method, target); response.Code != want {
						t.Errorf("%s %s: status %d, want %d", method, target, response.Code, want)
					}
				}
				// An action's own Authorize answers first.
				if response := serve(http.MethodPost, beneath+"secret"); response.Code != http.StatusNotFound {
					t.Errorf("an action that Authorize denies as not found: status %d, want 404", response.Code)
				}
			}

			if test.want[0] == http.StatusInternalServerError {
				return
			}
			page := html.UnescapeString(serve(http.MethodGet, "/events/table").Body.String())
			for i, want := range test.want {
				_, row, found := strings.Cut(page, `data-row-id="`+strconv.Itoa(i+1)+`"`)
				row, _, _ = strings.Cut(row, "<tr")
				if !found || !strings.Contains(row, `aria-haspopup="menu"`) {
					t.Fatalf("row %d has no menu button: %s", i+1, row)
				}
				for _, opens := range []string{"toggleAnchoredRowMenu", "onRowMenuTriggerKeydown", "/pin"} {
					if got := strings.Contains(row, opens); got != (want == http.StatusOK) {
						t.Errorf("row %d has %s: %v, want %v", i+1, opens, got, want == http.StatusOK)
					}
				}
			}
			enabled := 0
			for _, want := range test.want {
				if want == http.StatusOK {
					enabled++
				}
			}
			if got := strings.Count(page, "openRowContextMenu"); got != enabled {
				t.Errorf("%d rows open their menu on a right-click, want %d", got, enabled)
			}
		})
	}
}
