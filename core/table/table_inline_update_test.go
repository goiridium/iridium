package table_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/PuerkitoBio/goquery"

	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/network/wrapper"
)

// An inline-editable column excluded for the current request is not rendered,
// so its cells cannot be edited from the table. Its update route must not
// accept edits either: an app hiding a column from some users with
// ExcludeFn/IncludeFn would otherwise still let them change it by posting to
// the route directly, as long as the column's AuthorizeUsing check (written
// for the users who do see it) passes.
func TestInlineUpdateOfAnExcludedColumnIsNotFound(t *testing.T) {
	for _, excluded := range []bool{false, true} {
		t.Run(map[bool]string{false: "included", true: "excluded"}[excluded], func(t *testing.T) {
			defaults.RegisterDefaultViews()
			rows := []renderedTableModel{{ID: 1, Status: "open"}}
			updates := 0
			definition := table.New[renderedTableModel](slicedriver.New(&rows, &sync.RWMutex{})).
				ID("events").
				Columns(columns.NewSelect[renderedTableModel]("Status").
					Options([]collections.Pair[string, string]{{Key: "open", Value: "Open"}, {Key: "closed", Value: "Closed"}}).
					ExcludeFn(func(*ctxdriver.Column) (bool, error) { return excluded, nil }).
					AuthorizeUsing(func(*ctxtable.InlineEdit[renderedTableModel]) bool { return true }).
					UpdateUsing(func(state string, ctx *ctxtable.InlineEdit[renderedTableModel]) error {
						updates++
						ctx.Model.Status = state
						_, err := ctx.Driver.Update(ctx.Request.Context(), ctx.Model)
						return err
					}))
			mux := http.NewServeMux()
			table.NewTableResolvable("/events", definition).RegisterRoutes(wrapper.NewGeneralMux(mux))

			form := url.Values{"Status": []string{"closed"}}
			req := httptest.NewRequest(http.MethodPost, "/events/table/inline/Status/1?feid=events", strings.NewReader(form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			recorder := httptest.NewRecorder()
			mux.ServeHTTP(recorder, req)

			if !excluded {
				if recorder.Code != http.StatusOK || updates != 1 || rows[0].Status != "closed" {
					t.Fatalf("included column: status %d, updates %d, value %q; want 200, 1, closed", recorder.Code, updates, rows[0].Status)
				}
				return
			}
			if recorder.Code != http.StatusNotFound {
				t.Fatalf("status = %d, want 404 for an excluded column", recorder.Code)
			}
			if updates != 0 || rows[0].Status != "open" {
				t.Fatalf("excluded column was updated: updates %d, value %q", updates, rows[0].Status)
			}
		})
	}
}

// An inline select column only stores one of the options it offers the
// current user (OptionsFn is how an app limits which statuses a role may
// pick). The select drops a value outside its options before validating it,
// so the check passed and the handler stored the posted value anyway.
func TestInlineSelectStoresOnlyItsOptions(t *testing.T) {
	for name, tc := range map[string]struct {
		posted string
		stored bool
	}{
		"an option":                   {posted: "closed", stored: true},
		"clearing a nullable cell":    {posted: "", stored: true},
		"a value outside the options": {posted: "approved-by-admin"},
		"a disabled option":           {posted: "archived"},
	} {
		t.Run(name, func(t *testing.T) {
			defaults.RegisterDefaultViews()
			rows := []renderedTableModel{{ID: 1, Status: "open"}}
			var saved []string
			definition := table.New[renderedTableModel](slicedriver.New(&rows, &sync.RWMutex{})).
				ID("events").
				Columns(columns.NewSelect[renderedTableModel]("Status").
					Field(fields.NewSelect[renderedTableModel]("Status").DisabledOptions([]string{"archived"})).
					OptionsFn(func(*ctxform.Field[renderedTableModel]) ([]collections.Pair[string, string], error) {
						return []collections.Pair[string, string]{{Key: "open", Value: "Open"}, {Key: "closed", Value: "Closed"}, {Key: "archived", Value: "Archived"}}, nil
					}).
					Nullable().
					AuthorizeUsing(func(*ctxtable.InlineEdit[renderedTableModel]) bool { return true }).
					UpdateUsing(func(state string, ctx *ctxtable.InlineEdit[renderedTableModel]) error {
						saved = append(saved, state)
						ctx.Model.Status = state
						_, err := ctx.Driver.Update(ctx.Request.Context(), ctx.Model)
						return err
					}))
			mux := http.NewServeMux()
			table.NewTableResolvable("/events", definition).RegisterRoutes(wrapper.NewGeneralMux(mux))

			form := url.Values{"Status": []string{tc.posted}}
			req := httptest.NewRequest(http.MethodPost, "/events/table/inline/Status/1?feid=events", strings.NewReader(form.Encode()))
			req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			recorder := httptest.NewRecorder()
			mux.ServeHTTP(recorder, req)

			if tc.stored {
				if recorder.Code != http.StatusOK || len(saved) != 1 || rows[0].Status != tc.posted {
					t.Fatalf("status %d, UpdateUsing got %q, stored %q; want %q stored", recorder.Code, saved, rows[0].Status, tc.posted)
				}
				return
			}
			if len(saved) != 0 || rows[0].Status != "open" {
				t.Fatalf("%q was stored: status %d, UpdateUsing got %q, stored %q", tc.posted, recorder.Code, saved, rows[0].Status)
			}
		})
	}
}

// An edit answers with its cell alone, drawn from the edit's own request. A
// panel at a path takes that path off its requests, and a request's path is
// decoded, so the cell posted its next change to an address nothing answers.
func TestAnInlineSelectCanBeChangedAgain(t *testing.T) {
	defaults.RegisterDefaultViews()
	for _, key := range []string{"7", "a/b", "50%"} {
		rows := []codedRow{{ID: key, Status: "open"}}
		definition := table.New[codedRow](slicedriver.New(&rows, &sync.RWMutex{})).
			ID("events").
			Columns(columns.NewSelect[codedRow]("Status").
				Options([]collections.Pair[string, string]{collections.Option("open", "Open"), collections.Option("closed", "Closed")}).
				AuthorizeUsing(func(*ctxtable.InlineEdit[codedRow]) bool { return true }).
				UpdateUsing(func(state string, ctx *ctxtable.InlineEdit[codedRow]) error {
					ctx.Model.Status = state
					_, err := ctx.Driver.Update(ctx.Request.Context(), ctx.Model)
					return err
				}))
		panel := http.NewServeMux()
		table.NewTableResolvable("/events", definition).RegisterRoutes(wrapper.NewGeneralMux(panel))
		server := http.StripPrefix("/admin", http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			panel.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), ctxkeys.PanelPath, "/admin")))
		}))

		first := "/admin/events/table/inline/Status/" + url.PathEscape(key) + "?feid=events"
		address := first
		for _, status := range []string{"closed", "open", "closed"} {
			request := httptest.NewRequest(http.MethodPost, address, strings.NewReader(url.Values{"Status": {status}}.Encode()))
			request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			response := httptest.NewRecorder()
			server.ServeHTTP(response, request)
			if response.Code != http.StatusOK || rows[0].Status != status {
				t.Fatalf("row %q: changing it to %s at %s answered %d and stored %q", key, status, address, response.Code, rows[0].Status)
			}
			cell, err := goquery.NewDocumentFromReader(response.Body)
			if err != nil {
				t.Fatal(err)
			}
			if address = cell.Find("[hx-post]").AttrOr("hx-post", ""); address != first {
				t.Fatalf("row %q: the cell posts its next change to %q, want %q", key, address, first)
			}
		}
	}
}
