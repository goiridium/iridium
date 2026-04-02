// Package drivertest provides shared test helpers and a behavioural suite for
// implementations of driver.IDriver[T].  It is intended to be imported by
// driver-specific test packages only — it is not part of the public API.
package drivertest

import (
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/network/request"
)

// Ensure TestColumn implements IDriverColumn at compile time.
var _ driver.IDriverColumn[TestModel] = (*TestColumn[TestModel])(nil)

// -----------------------------------------------------------------------
// Column helper
// -----------------------------------------------------------------------

// TestColumn is a minimal driver.IDriverColumn[T] implementation for tests.
type TestColumn[T core.Model] struct {
	Key               string
	RelationshipName  string
	Searchable        bool
	Sortable          bool
	SearchQueryFn     any
	SortQueryFn       any
	CustomSearchQuery bool
	CustomSortQuery   bool
	StateCallbackFn   func(val string, ctx *ctxDriver.TableCell[T]) string
}

func (c *TestColumn[T]) GetKey() string               { return c.Key }
func (c *TestColumn[T]) GetRelationshipName() string  { return c.RelationshipName }
func (c *TestColumn[T]) IsSearchable() bool           { return c.Searchable }
func (c *TestColumn[T]) IsSortable() bool             { return c.Sortable }
func (c *TestColumn[T]) GetSearchQuery() any          { return c.SearchQueryFn }
func (c *TestColumn[T]) GetSortQuery() any            { return c.SortQueryFn }
func (c *TestColumn[T]) UsingCustomSearchQuery() bool { return c.CustomSearchQuery }
func (c *TestColumn[T]) UsingCustomSortQuery() bool   { return c.CustomSortQuery }
func (c *TestColumn[T]) GetStateCallback() func(val string, ctx *ctxDriver.TableCell[T]) string {
	return c.StateCallbackFn
}

// Col creates a plain column (not searchable, not sortable).
func Col[T core.Model](key string) *TestColumn[T] {
	return &TestColumn[T]{Key: key}
}

// SearchableCol creates a column that participates in default search.
func SearchableCol[T core.Model](key string) *TestColumn[T] {
	return &TestColumn[T]{Key: key, Searchable: true}
}

// SortableCol creates a column that participates in default sort.
func SortableCol[T core.Model](key string) *TestColumn[T] {
	return &TestColumn[T]{Key: key, Sortable: true}
}

// ColWithState creates a plain column with a state-transform callback.
// The callback receives the raw string value for the cell and may return any
// replacement string.  Use this to test that drivers invoke the callback and
// propagate its return value into row.Data.
func ColWithState[T core.Model](key string, fn func(val string, ctx *ctxDriver.TableCell[T]) string) *TestColumn[T] {
	return &TestColumn[T]{Key: key, StateCallbackFn: fn}
}

// RelCol creates a column with an explicit relationship name.
// This tells the driver which association to preload.
func RelCol[T core.Model](key, relationshipName string) *TestColumn[T] {
	return &TestColumn[T]{Key: key, RelationshipName: relationshipName}
}

// Cols converts a variadic list of *TestColumn[T] to []driver.IDriverColumn[T].
func Cols[T core.Model](cs ...*TestColumn[T]) []driver.IDriverColumn[T] {
	out := make([]driver.IDriverColumn[T], len(cs))
	for i, c := range cs {
		out[i] = c
	}
	return out
}

// -----------------------------------------------------------------------
// Filter helper
// -----------------------------------------------------------------------

// TestFilter is a minimal driver.IDriverFilter[T] implementation for tests.
type TestFilter[T core.Model] struct {
	Key            string
	DriverName     string
	Callback       any
	CustomCallback bool
}

func (f *TestFilter[T]) GetKey() string                 { return f.Key }
func (f *TestFilter[T]) GetDriverName() string          { return f.DriverName }
func (f *TestFilter[T]) GetQueryCallback() any          { return f.Callback }
func (f *TestFilter[T]) UsingCustomQueryCallback() bool { return f.CustomCallback }

// Filters converts a variadic list of *TestFilter[T] to []driver.IDriverFilter[T].
func Filters[T core.Model](fs ...*TestFilter[T]) []driver.IDriverFilter[T] {
	out := make([]driver.IDriverFilter[T], len(fs))
	for i, f := range fs {
		out[i] = f
	}
	return out
}

// -----------------------------------------------------------------------
// Context helpers
// -----------------------------------------------------------------------

// NewCtx builds a *ctxDriver.Column from a TableRequest.
func NewCtx(req request.TableRequest) *ctxDriver.Column {
	return &ctxDriver.Column{
		Context:      context.NewContext(nil, nil),
		TableRequest: req,
	}
}

// DefaultCtx returns a context for page 1 with 10 items per page and no filters.
func DefaultCtx() *ctxDriver.Column {
	return NewCtx(request.TableRequest{
		Page:    1,
		PerPage: 10,
		Filters: make([]request.TableFilter, 0),
		Sort:    make([]request.TableSort, 0),
	})
}
