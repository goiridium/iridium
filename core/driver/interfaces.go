package driver

import (
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
)

// IDriver is the persistence abstraction behind every Resource, Table, and
// Form. A driver owns where records for model T live (SQL database, in-memory
// slice, REST API, etc.) and exposes the CRUD + list-query surface the
// framework needs to render tables and run form submissions.
//
// The Supports* flags advertise optional capabilities. A driver that returns
// false from SupportsFiltering is still valid - the framework hides the
// filter UI. Drivers that return true must also implement IQueryableDriver
// so the framework can push filter/search/sort into the query plan; otherwise
// the framework falls back to in-memory filtering of ListQuery results.
//
// Implementations are expected to be safe for concurrent use across requests.
type IDriver[T core.Model] interface {
	// GetName returns a stable identifier for logs and debug tooling
	// (e.g. "gorm", "array"). Not shown to end users.
	GetName() string

	// ListQuery returns rows matching the given column selection and filters.
	// Drivers must use ctx.PaginationBounds() for the effective offset and
	// limit because live infinite refreshes can request a bounded page window.
	ListQuery(columns []IDriverColumn[T], filters []IDriverFilter[T], ctx *ctxDriver.Column) (*ListQueryResult[T], error)
	// FindByID returns the row whose primary key matches id, optionally
	// preloading the named relations (driver-specific - a flat array driver
	// can ignore them).
	FindByID(id string, relations ...string) (*T, error)

	// Create inserts one or more records and returns the persisted rows
	// (with generated IDs populated).
	Create(v ...*T) ([]*T, error)
	// Update persists changes to existing records matched by primary key.
	Update(v ...*T) ([]*T, error)
	// Upsert inserts missing records and updates existing ones, matched
	// by primary key.
	Upsert(v ...*T) ([]*T, error)
	// Delete removes the given records by primary key.
	Delete(v ...*T) error

	// SupportsFiltering reports whether the driver can apply column filters
	// in its query plan. If false, the framework hides the filter UI.
	SupportsFiltering() bool
	// SupportsSearching reports whether the driver accepts free-text search.
	SupportsSearching() bool
	// SupportsSorting reports whether the driver honors column sort order
	// pushed down through the query plan.
	SupportsSorting() bool
}

// IQueryableDriver extends IDriver with the ability to accept filter/search/
// sort directives during query building. Drivers that return true from any
// Supports* flag on IDriver must implement this interface.
//
// The Apply* methods mutate ctx to accumulate query state; the framework
// calls them in sequence before invoking ListQuery.
type IQueryableDriver[T core.Model] interface {
	IDriver[T]
	// ApplyFilter narrows the query by the named filter with the given
	// user-supplied value.
	ApplyFilter(filterName string, value string, ctx *ctxDriver.Column) error
	// ApplySearch applies a free-text search term across whichever columns
	// the driver considers searchable.
	ApplySearch(searchTerm string, ctx *ctxDriver.Column) error
	// ApplySort sets the sort column and direction ("asc" or "desc").
	ApplySort(column string, direction string, ctx *ctxDriver.Column) error
}

// ICursorDriver provides keyset traversal for infinite tables. The cursor is
// owned by the driver because only the data source knows how its complete sort
// tuple maps to a safe before/after predicate. Keyset traversal prevents offset
// drift; an immutable audit traversal additionally requires the driver to bind
// its cursor to a database snapshot or versioned data source.
type ICursorDriver[T core.Model] interface {
	IDriver[T]
	ListCursorQuery(columns []IDriverColumn[T], filters []IDriverFilter[T], ctx *ctxDriver.Column) (*ListQueryResult[T], error)
}

type ListQueryResult[T core.Model] struct {
	Columns         []string
	Rows            []ListQueryResultRow[T]
	Count           int64
	Page            int64
	Limit           int
	CursorPaginated bool
	StartCursor     string
	HasNextPage     bool
	HasPreviousPage bool
}

type ListQueryResultRow[T core.Model] struct {
	ID     string
	Data   []string
	Model  T
	Cursor string
}
