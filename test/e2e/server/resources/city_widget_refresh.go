package resources

import (
	"net/http"
	"strconv"
	"sync"

	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/context/ctxwidget"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/core/widget/formwidget"
	"github.com/goiridium/iridium/core/widget/stats"
	"github.com/goiridium/iridium/core/widget/tablewidget"
)

// newWidgetRefreshPage shows a table of cities, their number, a form that adds
// one and a form of notes, each in a widget, for the specs that refresh one
// widget and check that the others stay as they are. Its action hides the table
// and the number from the browser it runs in.
func newWidgetRefreshPage() pages.IPanelPage {
	var mu sync.RWMutex
	cities := []City{{Name: "Calgary"}, {Name: "Halifax"}, {Name: "Regina"}}
	source := slicedriver.New(&cities, &mu)

	const hidden = "e2e-cities-hidden"
	isHidden := func(ctx *ctxwidget.Widget) (bool, error) {
		_, err := ctx.Request.Cookie(hidden)
		return err == nil, nil
	}
	refresh := func(ctx *ctxform.FormSubmit[City]) error {
		ctx.RefreshWidget("cities")
		ctx.RefreshWidget("number")
		return nil
	}
	return pages.NewCustomPanelPage("Widget refresh", "widget-refresh").
		Title("Widget refresh").
		HeaderActions(page.NewHeaderAction[any]("Hide the cities").Callback(func(ctx *ctxpanel.PanelPage) error {
			http.SetCookie(ctx.Writer, &http.Cookie{Name: hidden, Value: "true", Path: "/"})
			ctx.RefreshWidget("cities")
			ctx.RefreshWidget("number")
			return nil
		})).
		HeaderWidgets(
			stats.New("number").HiddenFn(isHidden).Stats(stats.NewStat("").Title("Cities").
				DescriptionFn(func(*ctxwidget.Widget) (string, error) {
					mu.RLock()
					defer mu.RUnlock()
					return strconv.Itoa(len(cities)), nil
				})),
			tablewidget.New("cities", table.New[City](source).ID("refreshed-cities").
				Columns(columns.NewText[City]("Name").Searchable())).HiddenFn(isHidden),
			formwidget.New("add", form.New[City](source).Operation("create").
				Schema(fields.NewInput[City]("Name").Required()).
				AfterAction(refresh)),
			formwidget.New("notes", form.New[City](nil).
				Schema(
					fields.NewTextArea[City]("Notes"),
					fields.NewSelect[City]("Region").Options(cityRegionOptions),
				).
				Action(func(*ctxform.FormSubmit[City]) error { return nil })),
		).
		NavHidden()
}
