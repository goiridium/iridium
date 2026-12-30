package table

import (
	"fmt"
	"net/http"
	"reflect"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/routes"
	"github.com/goiridium/iridium/internal/registry"
	routes2 "github.com/goiridium/iridium/network/routes"
	"github.com/goiridium/iridium/network/wrapper"
)

const DefaultPollRateMs = 4000

// assertModelHasID panics at construction time if the table's model has no
// exported ID field. Rows are referenced by ID for selection, bulk actions,
// and row links, so an ID-less model silently breaks those features at runtime
// — failing fast at boot with a clear message is far easier to diagnose.
func assertModelHasID[M core.Model]() {
	var zero M
	t := reflect.TypeOf(zero)
	for t != nil && t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	// If we can't introspect the type (e.g. it's not a struct), don't block.
	if t == nil || t.Kind() != reflect.Struct {
		return
	}
	if _, ok := t.FieldByName("ID"); !ok {
		if _, ok := t.FieldByName("Id"); !ok {
			panic(fmt.Sprintf(
				"table model %q has no exported ID field: a table finds its rows by it, for row selection, actions and links. "+
					"Embed gorm.Model or add an ID field. If the key has another name in the database, a tag keeps that name: "+
					"ID string `gorm:\"primaryKey;column:code\"`. A model with GetID and SetID methods (core.IDAware) needs the field too.",
				t.Name(),
			))
		}
	}
}

// inlineUpdateRoute takes the edits of a table's cells, beneath the table's
// own route.
const inlineUpdateRoute = "/table/inline/{" + routes2.TableColumnParam + "}/{" + routes2.TableRowParam + "}"

type TableResolvable[M core.Model] struct {
	TableDefinition  *TableDefinition[M]
	RootSlug         string
	TableSlug        string
	DataSlug         string
	RowSlug          string
	SelectionSlug    string
	InlineUpdateSlug string
	SlugResolverFn   routes.SlugResolver
}

func NewTableResolvable[M core.Model](prefixSlug string, tableDefinition *TableDefinition[M]) *TableResolvable[M] {
	RegisterTableResolvers[M]()
	assertModelHasID[M]()
	return &TableResolvable[M]{
		TableDefinition:  tableDefinition,
		RootSlug:         prefixSlug,
		TableSlug:        prefixSlug + "/table",
		DataSlug:         prefixSlug + "/table/data",
		RowSlug:          prefixSlug + "/table/row",
		SelectionSlug:    prefixSlug + "/table/selection",
		InlineUpdateSlug: prefixSlug + inlineUpdateRoute,
	}
}

func (rt *TableResolvable[M]) SetSlug(slug string) {
	rt.RootSlug = slug
	rt.TableSlug = slug + "/table"
	rt.DataSlug = slug + "/table/data"
	rt.RowSlug = slug + "/table/row"
	rt.SelectionSlug = slug + "/table/selection"
	rt.InlineUpdateSlug = slug + inlineUpdateRoute
}

func (rt *TableResolvable[M]) RegisterRoutes(mux wrapper.IMux) {
	RegisterRoutes(rt, mux)
}

// Resolvers

func (rt *TableResolvable[M]) Resolve(ctx *ctxdriver.Column) *TableConcrete[M] {
	return registry.MustResolveConcreteWithContext[*TableResolvable[M], *TableConcrete[M], *ctxdriver.Column](
		ctx, resolvers.TableResolver, rt,
	)
}

func (rt *TableResolvable[M]) ResolveRaw(httpWriter http.ResponseWriter, httpRequest *http.Request) templ.Component {
	tableInstance := registry.MustResolveConcreteWithRequest[*TableResolvable[M], *TableInstance, *ctxdriver.Column](
		httpWriter, httpRequest, resolvers.TableResolverList, rt,
	)
	return tableInstance.Component()
}
