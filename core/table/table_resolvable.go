package table

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/routes"
	"github.com/iridiumgo/iridium/network/wrapper"
)

const DefaultPollRateMs = 4000

type TableResolvable[M core.Model] struct {
	TableDefinition *TableDefinition[M]
	RootSlug        string
	TableSlug       string
	DataSlug        string
	RowSlug         string
	SlugResolverFn  routes.SlugResolver
}

func NewResolvableTable[M core.Model](prefixSlug string, tableDefinition *TableDefinition[M]) *TableResolvable[M] {
	return &TableResolvable[M]{
		TableDefinition: tableDefinition,
		RootSlug:        prefixSlug,
		TableSlug:       prefixSlug + "/table",
		DataSlug:        prefixSlug + "/table/data",
		RowSlug:         prefixSlug + "/table/row",
	}
}

func (rt *TableResolvable[M]) SetSlug(slug string) {
	rt.RootSlug = slug
	rt.TableSlug = slug + "/table"
	rt.DataSlug = slug + "/table/data"
	rt.RowSlug = slug + "/table/row"
}

func (rt *TableResolvable[M]) RegisterRoutes(mux wrapper.IMux) {
	RegisterRoutes(rt, mux)
}

// Resolvers

func (rt *TableResolvable[M]) Resolve(ctx *ctxDriver.Column) *TableConcrete[M] {
	return bootstrap.MustResolveConcreteWithContext[*TableResolvable[M], *TableConcrete[M], *ctxDriver.Column](
		ctx, resolvers.TableResolver, rt,
	)
}

func (rt *TableResolvable[M]) ResolveRaw(httpWriter http.ResponseWriter, httpRequest *http.Request) templ.Component {
	tableInstance := bootstrap.MustResolveConcreteWithRequest[*TableResolvable[M], *TableInstance[M], *ctxDriver.Column](
		httpWriter, httpRequest, resolvers.TableResolverList, rt,
	)
	return tableInstance.Component()
}
