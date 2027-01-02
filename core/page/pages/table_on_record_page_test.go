package pages_test

import (
	"fmt"
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"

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

	var seen, searched []string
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
					Schema(fields.NewInput[lineNote]("Text"), fields.NewSelect[lineNote]("LineID").
						SearchResultsUsing(func(ctx *ctxform.SelectSearch) ([]collections.Pair[string, string], error) {
							id, err := ctx.IntParam("id", 1, 100)
							searched = append(searched, fmt.Sprintf("%q id=%s %d %v", ctx.Search, ctx.Param("id"), id, err))
							return nil, nil
						}))),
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
			seen, searched = nil, nil
			at := strings.NewReplacer("{id}", "7", "{order}", "7").Replace(route)
			page := pages.NewCustomPanelPage("Order", route).FooterWidgets(build())
			mux := http.NewServeMux()
			page.CompileRoute("")
			page.RegisterRoutes(wrapper.NewGeneralMux(mux))
			var cookies []*http.Cookie
			serve := func(method, target string, form url.Values) string {
				t.Helper()
				request := httptest.NewRequest(method, target, strings.NewReader(form.Encode()))
				request.Header.Set("HX-Request", "true")
				request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
				for _, cookie := range cookies {
					request.AddCookie(cookie)
				}
				response := httptest.NewRecorder()
				mux.ServeHTTP(response, request)
				cookies = append(cookies, response.Result().Cookies()...)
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

			// The form's select searches for the row, as it's shown and as its user types.
			state := renderedFormState.FindStringSubmatch(modal)
			if state == nil {
				t.Fatalf("the note's form has no state: %s", modal)
			}
			serve(http.MethodPost, find(modal, "2/note/modal/form/search")+"?field=LineID",
				url.Values{"q": {"rug"}, form.StateFieldName: {html.UnescapeString(state[1])}})
			if want := []string{`"" id=2 2 <nil>`, `"rug" id=2 2 <nil>`}; !slices.Equal(slices.Compact(searched), want) {
				t.Errorf("the form's select searched with %q, want %q", slices.Compact(searched), want)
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

type tagged struct {
	ID    string
	State string
}

// A browser takes "." and ".." out of a URL's path, percent-encoded or not, and
// a record can have either for its key. Everything a row offers, and its record
// page, still reaches the row's own record.
func TestARowReachesItsRecordWhateverItsKey(t *testing.T) {
	defaults.RegisterDefaultViews()
	configureFormState(t)
	var tags []tagged
	for _, key := range []string{".", "..", "~.", "~~..", "~", "...", "../..", "a/b", "50%", "plain"} {
		tags = append(tags, tagged{ID: key, State: "open"})
	}
	source := slicedriver.New(&tags, nil)
	reached := ""
	reach := func(ctx *ctxtable.TableRowAction[tagged]) error {
		reached = ctx.Model.ID
		return nil
	}
	view := pages.NewPanelFormRecordPage[tagged]("View", "/tags/{id}", form.New[tagged](source).Schema(fields.NewInput[tagged]("ID")))
	list := pages.NewPanelTablePage[tagged]("Tags", "/tags", table.New[tagged](source).ID("tags").
		Columns(columns.NewSelect[tagged]("State").
			Options([]collections.Pair[string, string]{collections.Option("open", "Open"), collections.Option("sent", "Sent")}).
			AuthorizeUsing(func(*ctxtable.InlineEdit[tagged]) bool { return true }).
			UpdateUsing(func(_ string, ctx *ctxtable.InlineEdit[tagged]) error {
				reached = ctx.Model.ID
				return nil
			})).
		RowActions(
			tableactions.NewRowAction[tagged]("ship").Callback(reach),
			tableactions.NewRowAction[tagged]("rename").ModalForm(form.New[tagged](source).Schema(fields.NewInput[tagged]("ID"))),
		).
		GroupedActions(tableactions.NewRowGroupedActions[tagged]().MenuActions(tableactions.NewMenuAction[tagged]("hold").Callback(reach))).
		ClickRecordPage(view))
	mux := http.NewServeMux()
	for _, page := range []pages.IPanelPage{list, view} {
		page.CompileRoute("")
		page.RegisterRoutes(wrapper.NewGeneralMux(mux))
	}
	// browse requests an address as a browser does.
	browse := func(method, address string, form url.Values) (*goquery.Document, int) {
		t.Helper()
		parsed, err := url.Parse(regexp.MustCompile(`(?i)%2e`).ReplaceAllString(address, "."))
		if err != nil {
			t.Fatalf("%q isn't an address: %v", address, err)
		}
		request := httptest.NewRequest(method, (&url.URL{Path: "/"}).ResolveReference(parsed).String(), strings.NewReader(form.Encode()))
		request.Header.Set("HX-Request", "true")
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		response := httptest.NewRecorder()
		mux.ServeHTTP(response, request)
		document, err := goquery.NewDocumentFromReader(response.Body)
		if err != nil {
			t.Fatal(err)
		}
		return document, response.Code
	}

	shown, _ := browse(http.MethodGet, "/tags", nil)
	rows := shown.Find("tr[data-row-id]")
	if rows.Length() != len(tags) {
		t.Fatalf("the table shows %d rows, want %d", rows.Length(), len(tags))
	}
	rows.Each(func(_ int, row *goquery.Selection) {
		key := row.AttrOr("data-row-id", "")
		for name, selector := range map[string]string{
			"row action": `[hx-post*="ship"]`, "menu action": `[hx-post*="hold"]`, "inline edit": `[hx-post*="/inline/"]`,
		} {
			reached = ""
			address := row.Find(selector).AttrOr("hx-post", "")
			if _, status := browse(http.MethodPost, address, url.Values{"State": {"sent"}}); status != http.StatusOK || reached != key {
				t.Errorf("%q: the %s at %q answered %d and reached %q", key, name, address, status, reached)
			}
		}
		for name, address := range map[string]string{
			"modal form":  row.Find(`[hx-get*="rename"]`).AttrOr("hx-get", ""),
			"record page": row.AttrOr("hx-get", ""),
		} {
			page, status := browse(http.MethodGet, address, nil)
			if loaded := page.Find(`input[name="ID"]`).AttrOr("value", ""); status != http.StatusOK || loaded != key {
				t.Errorf("%q: the %s at %q answered %d and loaded %q", key, name, address, status, loaded)
			}
		}
	})
}
