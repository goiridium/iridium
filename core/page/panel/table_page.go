package panel

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/table"
	networkTable "github.com/iridiumgo/iridium/network/core/table"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type TablePage[T any] struct {
	page.BasePage
	*table.TableResolvable[T]
}

func NewTablePage[T any](name string, slug string, t *table.TableDefinition[T]) *TablePage[T] {
	resolvableTable := table.NewResolvableTable[T](slug, t)
	tp := &TablePage[T]{
		BasePage:        page.NewBasePage(name, slug),
		TableResolvable: resolvableTable,
	}
	return tp
}

func (fp *TablePage[T]) GetComponent(w http.ResponseWriter, r *http.Request) (templ.Component, error) {
	return fp.TableResolvable.ResolveRaw(w, r), nil
}

func (fp *TablePage[T]) RegisterRoutes(mux wrapper.IMux) {
	fp.BasePage.RegisterRoutes(mux, fp.GetComponent)
	networkTable.RegisterRoutes[T](fp.TableResolvable, mux)
}
