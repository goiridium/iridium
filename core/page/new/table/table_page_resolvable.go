package table

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/table"
	networkTable "github.com/iridiumgo/iridium/network/core/table"
	"github.com/iridiumgo/iridium/network/wrapper"
	new2 "github.com/iridiumgo/iridium/view/pages/new"
)

type TablePage[T any] struct {
	page.BasePage
	new2.PanelPage
	*table.TableResolvable[T]
}

func NewTablePageResolvable[T any](name string, slug string, table *table.TableResolvable[T]) *TablePage[T] {
	return &TablePage[T]{
		BasePage:        page.NewBasePage(name, slug),
		TableResolvable: table,
	}
}

func (fp *TablePage[T]) GetComponent(w http.ResponseWriter, r *http.Request) (templ.Component, error) {
	return fp.TableResolvable.ResolveRaw(w, r), nil
}

func (fp *TablePage[T]) RegisterRoutes(mux wrapper.IMux) {
	fp.BasePage.RegisterRoutes(mux)
	networkTable.RegisterRoutes[T](*fp.TableResolvable, mux)
}
