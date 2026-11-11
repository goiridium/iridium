package table_test

import (
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap"
	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/table"
	tableComponents "github.com/goiridium/iridium/core/table/column/components"
	"github.com/goiridium/iridium/core/table/filter"
	"github.com/goiridium/iridium/network/wrapper"
)

// serveTableOf registers the table's routes on a fresh mux and returns the
// response to a GET of url, as serveTable does for a table of any model.
func serveTableOf[M any](t *testing.T, definition *table.TableDefinition[M], url string) *httptest.ResponseRecorder {
	t.Helper()
	defaults.RegisterDefaultViews()
	mux := http.NewServeMux()
	table.NewTableResolvable("/events", definition).RegisterRoutes(wrapper.NewGeneralMux(mux))
	recorder := httptest.NewRecorder()
	mux.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, url, nil))
	return recorder
}

// overriddenViewModel is used by these tests alone: an override is made for
// one model's types, and must not reach the tables of other tests.
type overriddenViewModel struct {
	ID     uint
	Name   string
	Status string
}

// An app replaces one model's column or tab filter view by overriding the
// view for that model's column instance or tab filter, and can wrap
// Iridium's view with ViewFor. The views take a model-free cell (and
// filter.ITabFilterView), so an override for the model's own type compiled
// but was never used: the table rendered Iridium's views.
func TestColumnAndTabFilterViewsOverriddenForTheirModelRender(t *testing.T) {
	bootstrap.OverrideView(views.TextColumn, func(c *tableComponents.TextColumnInstance[overriddenViewModel]) (templ.Component, error) {
		base, ok := bootstrap.ViewFor[*tableComponents.TextColumnInstance[overriddenViewModel]](views.TextColumn)
		if !ok {
			return templ.Raw(`<td data-col-key="Name">no view to wrap</td>`), nil
		}
		wrapped, err := base(c)
		if err != nil {
			return nil, err
		}
		return templ.ComponentFunc(func(ctx context.Context, w io.Writer) error {
			if _, err := io.WriteString(w, `<template data-wrapped-cell="`+c.ValueStr+`"></template>`); err != nil {
				return err
			}
			return wrapped.Render(ctx, w)
		}), nil
	})
	bootstrap.OverrideView(views.TableTabsFilter, func(f *filter.TabFilterConcrete[overriddenViewModel]) (templ.Component, error) {
		return templ.Raw(`<div data-overridden-tabs="` + f.GetName() + `"></div>`), nil
	})

	rows := []overriddenViewModel{{ID: 1, Name: "Ada", Status: "open"}}
	definition := table.NewTable[overriddenViewModel](slicedriver.NewSliceDriver(&rows, nil)).
		FEID("overridden").
		Columns(tableComponents.NewTextColumnResolvable[overriddenViewModel]("Name")).
		Filters(filter.NewTabFilterResolvable[overriddenViewModel]("Status").
			Tabs([]collections.Pair[string, string]{{Key: "open", Value: "Open"}}))

	body := responseBody(t, serveTableOf(t, definition, "/events/table"))
	if !strings.Contains(body, `data-wrapped-cell="Ada"`) {
		t.Errorf("the override of the model's text column view was not used:\n%s", body)
	}
	if strings.Contains(body, "no view to wrap") {
		t.Error("ViewFor found no view for the column instance to wrap")
	}
	if !strings.Contains(cellMarkup(t, body, "Name"), "Ada") {
		t.Errorf("the wrapped view of Iridium did not render the cell:\n%s", body)
	}
	if !strings.Contains(body, `data-overridden-tabs="Status"`) {
		t.Errorf("the override of the model's tab filter view was not used:\n%s", body)
	}
}
