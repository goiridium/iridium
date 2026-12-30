package pages_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/core/table/tableactions"
	"github.com/goiridium/iridium/core/widget/tablewidget"
	"github.com/goiridium/iridium/network/wrapper"
)

type orderLine struct {
	ID      uint
	OrderID string
	Name    string
	Status  string
}

type lineNote struct {
	ID     uint
	LineID string
	Text   string
}

// A table's own routes have a name of their own for the row, so a page at {id}
// can show a table: net/http refuses a route that names {id} twice. There the
// table's driver reads the page's record as "id"; a row's callbacks, its modal
// form and the links they make read the row.
func TestATableOnARecordsPageTellsItsRowsFromTheRecord(t *testing.T) {
	defaults.RegisterDefaultViews()
	configureFormState(t)
	// Line 7 belongs to another order: nothing on order 7's page may load it.
	lines := []orderLine{{1, "7", "Lamp", "open"}, {2, "7", "Rug", "open"}, {7, "8", "Somebody else's", "open"}}
	notes := []lineNote{}
	edit := pages.NewPanelFormRecordPage[orderLine]("Edit", "/lines/{id}/edit", form.New[orderLine](slicedriver.New(&lines, nil)))
	edit.CompileRoute("")

	var seen []string
	saw := func(where string, param func(string) string, r *http.Request) {
		link, err := edit.URL(r)
		if err != nil {
			t.Errorf("%s: %v", where, err)
		}
		seen = append(seen, where+" id="+param("id")+" link="+link)
	}
	// build makes the lines table for one page: a table belongs to one.
	build := func() *tablewidget.TableWidgetResolvable[orderLine] {
		return tablewidget.New("lines", table.New[orderLine](nil).ID("lines").
			ClickToSelect().
			DriverFn(func(ctx *ctxdriver.TableResolve) (driver.IDriver[orderLine], error) {
				order := ctx.Param("id")
				if order == "" || ctx.Param("order") != "" {
					order = ctx.Param("order")
				}
				return slicedriver.New(&lines, nil).WithGlobalQuery(func(get func(int) *orderLine, n int) []int {
					var theirs []int
					for i := range n {
						if get(i).OrderID == order {
							theirs = append(theirs, i)
						}
					}
					return theirs
				}), nil
			}).
			Columns(
				columns.NewText[orderLine]("Name"),
				columns.NewSelect[orderLine]("Status").
					Options([]collections.Pair[string, string]{collections.Option("open", "Open"), collections.Option("sent", "Sent")}).
					AuthorizeUsing(func(*ctxtable.InlineEdit[orderLine]) bool { return true }).
					UpdateUsing(func(_ string, ctx *ctxtable.InlineEdit[orderLine]) error {
						saw("inline edit", ctx.Param, ctx.Request)
						return nil
					}),
			).
			RowActions(
				tableactions.NewRowAction[orderLine]("ship").Callback(func(ctx *ctxtable.TableRowAction[orderLine]) error {
					saw("row action on "+ctx.Model.Name, ctx.Param, ctx.Request)
					return nil
				}),
				tableactions.NewRowAction[orderLine]("note").ModalForm(form.New[lineNote](slicedriver.New(&notes, nil)).
					Operation("create").
					FillModel(func(ctx *ctxform.FormSubmit[lineNote]) (*lineNote, error) {
						saw("modal form", ctx.Param, ctx.Request)
						return &lineNote{LineID: ctx.Param("id")}, nil
					}).
					Schema(fields.NewInput[lineNote]("Text"))),
				tableactions.NewRowAction[orderLine]("edit").ModalForm(form.New[orderLine](slicedriver.New(&lines, nil)).
					Schema(fields.NewInput[orderLine]("Name"))),
			).
			GroupedActions(tableactions.NewRowGroupedActions[orderLine]().MenuActions(
				tableactions.NewMenuAction[orderLine]("hold").Callback(func(ctx *ctxtable.TableRowAction[orderLine]) error {
					saw("menu action on "+ctx.Model.Name, ctx.Param, ctx.Request)
					return nil
				}),
				// An app can build a menu's action without the table's constructor.
				actions.NewMenuAction[*ctxtable.TableRowAction[orderLine], orderLine]("rename").
					ModalForm(form.New[orderLine](slicedriver.New(&lines, nil)).Schema(fields.NewInput[orderLine]("Name"))),
			)).
			HeaderActions(tableactions.NewHeaderAction[orderLine]("add").ModalForm(form.New[orderLine](slicedriver.New(&lines, nil)).
				Schema(fields.NewInput[orderLine]("Name")))))
	}

	for _, route := range []string{"/orders/{id}", "/named/{order}"} {
		t.Run(route, func(t *testing.T) {
			seen = nil
			at := strings.NewReplacer("{id}", "7", "{order}", "7").Replace(route)
			page := pages.NewCustomPanelPage("Order", route).FooterWidgets(build())
			mux := http.NewServeMux()
			page.CompileRoute("")
			page.RegisterRoutes(wrapper.NewGeneralMux(mux))
			serve := func(method, target string, form url.Values) string {
				t.Helper()
				request := httptest.NewRequest(method, target, strings.NewReader(form.Encode()))
				request.Header.Set("HX-Request", "true")
				request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
				response := httptest.NewRecorder()
				mux.ServeHTTP(response, request)
				if response.Code >= http.StatusBadRequest {
					t.Errorf("%s %s: status %d: %.200s", method, target, response.Code, response.Body)
				}
				return response.Body.String()
			}
			// find returns the one address in body that ends in ending.
			find := func(body, ending string) string {
				t.Helper()
				match := regexp.MustCompile(`["'(;]((?:/[\w.-]+)+/` + ending + `)[?"')&]`).FindStringSubmatch(body)
				if match == nil {
					t.Fatalf("no address ends in %s: %s", ending, body)
				}
				return match[1]
			}

			shown := serve(http.MethodGet, at, nil)
			if !strings.Contains(shown, "Lamp") || !strings.Contains(shown, "Rug") || strings.Contains(shown, "Somebody else") {
				t.Fatalf("the page should show order 7's two lines alone: %s", shown)
			}
			for _, action := range []string{"2/ship", "2/menu-actions/hold"} {
				address := find(shown, action)
				if !strings.HasPrefix(address, at+"/lines/") {
					t.Errorf("%s posts to %s, want it beneath %s", action, address, at)
				}
				serve(http.MethodPost, address, nil)
			}
			serve(http.MethodPost, find(shown, "inline/Status/2"), url.Values{"Status": {"sent"}})
			modal := serve(http.MethodGet, find(shown, "2/note/modal/form"), nil)
			if address := find(modal, "2/note/modal/form/action"); !strings.HasPrefix(address, at+"/lines/") {
				t.Errorf("the note's form posts to %s, want it beneath %s", address, at)
			}
			want := []string{
				"row action on Rug id=2 link=/lines/2/edit",
				"menu action on Rug id=2 link=/lines/2/edit",
				"inline edit id=2 link=/lines/2/edit",
				"modal form id=2 link=/lines/2/edit",
			}
			if seen = slices.Compact(seen); !slices.Equal(seen, want) {
				t.Errorf("the row's callbacks saw\n%s\nwant\n%s", strings.Join(seen, "\n"), strings.Join(want, "\n"))
			}

			// "Select all" takes the lines of the order alone.
			if selected := serve(http.MethodGet, at+"/lines/table/selection?feid=lines", nil); strings.TrimSpace(selected) != `{"ids":["1","2"]}` {
				t.Errorf("the table selects %s, want the order's lines 1 and 2", selected)
			}

			for _, action := range []string{"2/edit", "2/menu-actions/rename"} {
				if modal := serve(http.MethodGet, find(shown, action+"/modal/form"), nil); !strings.Contains(modal, `value="Rug"`) {
					t.Errorf("the form of %s should load the row: %s", action, modal)
				}
			}
			if modal := serve(http.MethodGet, find(shown, "add/modal/form"), nil); strings.Contains(modal, "Somebody else") {
				t.Errorf("the table's add form loaded the line with the order's ID: %s", modal)
			}
		})
	}
}
