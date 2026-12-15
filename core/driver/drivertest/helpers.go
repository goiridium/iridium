// Package drivertest provides shared test helpers and a behavioural suite for
// implementations of driver.IDriver[T]. It is intended to be imported by
// driver-specific test packages only - it is not part of the public API.
package drivertest

import (
	stdcontext "context"

	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/network/request"
)

// -----------------------------------------------------------------------
// Column helper
// -----------------------------------------------------------------------

// TestColumn is a minimal driver.IDriverColumn[T] implementation for tests.
type TestColumn[T core.Model] struct {
	Key              string
	RelationshipName string
	Searchable       bool
	Sortable         bool
	StateCallbackFn  func(val string, ctx *ctxdriver.TableCell[T]) string
}

func (c *TestColumn[T]) GetKey() string              { return c.Key }
func (c *TestColumn[T]) GetRelationshipName() string { return c.RelationshipName }
func (c *TestColumn[T]) IsSearchable() bool          { return c.Searchable }
func (c *TestColumn[T]) IsSortable() bool            { return c.Sortable }
func (c *TestColumn[T]) GetStateCallback() func(val string, ctx *ctxdriver.TableCell[T]) string {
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
// replacement string. Use this to test that drivers invoke the callback and
// propagate its return value into row.Data.
func ColWithState[T core.Model](key string, fn func(val string, ctx *ctxdriver.TableCell[T]) string) *TestColumn[T] {
	return &TestColumn[T]{Key: key, StateCallbackFn: fn}
}

// RelCol creates a column with an explicit relationship name.
// This tells the driver which association to preload.
func RelCol[T core.Model](key, relationshipName string) *TestColumn[T] {
	return &TestColumn[T]{Key: key, RelationshipName: relationshipName}
}

func Cols[T core.Model](cs ...*TestColumn[T]) []*TestColumn[T] {
	return cs
}

// -----------------------------------------------------------------------
// Filter helper
// -----------------------------------------------------------------------

type TestFilter[T core.Model] struct {
	Key string
}

func (f *TestFilter[T]) GetKey() string { return f.Key }

func Filters[T core.Model](fs ...*TestFilter[T]) []*TestFilter[T] {
	return fs
}

// -----------------------------------------------------------------------
// Context helpers
// -----------------------------------------------------------------------

// NewCtx builds a *ctxdriver.Column from a TableRequest.
func NewCtx(req request.TableRequest) *ctxdriver.Column {
	return &ctxdriver.Column{Table: ctxdriver.Table{
		Context:      ctxbase.NewContext(nil, nil),
		TableRequest: req,
	}}
}

// DefaultCtx returns a context for page 1 with 10 items per page and no filters.
func DefaultCtx() *ctxdriver.Column {
	return NewCtx(request.TableRequest{
		Page:    1,
		PerPage: 10,
		Filters: make([]request.TableFilter, 0),
		Sort:    make([]request.TableSort, 0),
	})
}

type ListQueryResult[T core.Model] struct {
	Rows  []ListQueryResultRow[T]
	Count int64
	Page  int64
	Limit int
}

type ListQueryResultRow[T core.Model] struct {
	ID    string
	Data  []string
	Model T
}

// ListQuery adapts the shared behavioural suite to the backend-neutral driver
// contract. Row projection remains here only so the suite can assert returned
// models while table-core projection has its own focused tests.
func ListQuery[T core.Model](
	d driver.IDriver[T],
	columns []*TestColumn[T],
	availableFilters []*TestFilter[T],
	ctx *ctxdriver.Column,
) (*ListQueryResult[T], error) {
	fields := make([]driver.Field, 0, len(columns))
	searchFields := make([]string, 0, len(columns))
	sorts := make([]driver.Sort, 0, len(ctx.TableRequest.Sort))
	for _, column := range columns {
		fields = append(fields, driver.Field{Name: column.Key, Relationship: column.RelationshipName})
		if column.Searchable {
			searchFields = append(searchFields, column.Key)
		}
	}
	for _, requested := range ctx.TableRequest.Sort {
		sorts = append(sorts, driver.Sort{
			Field:     requested.Column,
			Direction: driver.Direction(requested.Direction.String()),
		})
	}
	filters := make([]driver.Filter, 0, len(ctx.TableRequest.Filters))
	filterKeys := make(map[string]struct{}, len(availableFilters))
	for _, available := range availableFilters {
		filterKeys[available.Key] = struct{}{}
	}
	for _, requested := range ctx.TableRequest.Filters {
		if _, exists := filterKeys[requested.Name]; !exists {
			continue
		}
		filters = append(filters, driver.Filter{Name: requested.Name, Values: requested.GetAll()})
	}
	offset, limit := ctx.PaginationBounds()
	page, err := d.Query(stdcontext.Background(), driver.Query{
		Fields:  fields,
		Filters: filters,
		Search:  driver.Search{Value: ctx.TableRequest.Search, Fields: searchFields},
		Sorts:   sorts,
		Offset:  offset,
		Limit:   limit,
	})
	if err != nil {
		return nil, err
	}

	rows := make([]ListQueryResultRow[T], 0, len(page.Models))
	for i := range page.Models {
		model := page.Models[i]
		values, err := form.ParseTypeToValues(ctxbase.RequestContext(ctx), &model)
		if err != nil {
			return nil, err
		}
		data := make([]string, 0, len(columns))
		for _, column := range columns {
			value := ""
			if candidates := values[column.Key]; len(candidates) > 0 {
				value = candidates[0]
			}
			if column.StateCallbackFn != nil {
				value = column.StateCallbackFn(value, &ctxdriver.TableCell[T]{
					Column: ctx,
					Model:  &model,
					Value:  value,
					Driver: d,
				})
			}
			data = append(data, value)
		}
		rows = append(rows, ListQueryResultRow[T]{
			ID:    core.GetID(&model),
			Data:  data,
			Model: model,
		})
	}
	return &ListQueryResult[T]{
		Rows:  rows,
		Count: page.Total,
		Page:  int64(ctx.TableRequest.Page),
		Limit: ctx.TableRequest.PerPage,
	}, nil
}
