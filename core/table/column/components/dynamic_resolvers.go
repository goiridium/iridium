package components

import (
	"reflect"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/internal/registry"
)

var tableColumnResolverTypes registry.Registrations

func registerTableColumnResolverOnce[T any](register func()) {
	tableColumnResolverTypes.Do(reflect.TypeFor[T](), register)
}

var instanceViewTypes registry.Registrations

// registerInstanceView registers, once, the view name for a column's own
// instance type I, rendering the view of the cell that cell gives. The column
// views take a cell, the same for every model, so they are compiled once;
// this view keeps one model's column view replaceable with an override for
// its instance type (*TextColumnInstance[Model]), which can wrap it with
// ViewFor.
func registerInstanceView[I any, C any](name string, cell func(I) C) {
	instanceViewTypes.Do(reflect.TypeFor[I](), func() {
		registry.RegisterNamedView(name, func(instance I) (templ.Component, error) {
			return registry.ResolveTypedView(name, cell(instance))
		})
	})
}

// instanceView renders instance with the view name for its own type, which
// renders its cell's unless an app overrides it.
func instanceView[I any, C any](name string, instance I, cell func(I) C) templ.Component {
	registerInstanceView(name, cell)
	return registry.MustResolveTypedView(name, instance)
}
