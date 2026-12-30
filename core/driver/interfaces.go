package driver

import (
	"context"
	"errors"
	"reflect"
	"strings"

	"github.com/goiridium/iridium/core"
)

// ErrNotFound is wrapped by the built-in drivers when a record does not exist
// or is outside the driver's scope, so callers can tell a missing record apart
// from a driver failure with errors.Is.
var ErrNotFound = errors.New("not found")

// IDriver owns persistence for model T. Table presentation and HTTP request
// state are deliberately excluded so the same definition can switch drivers
// at runtime.
type IDriver[T core.Model] interface {
	Query(context.Context, Query) (*Page[T], error)
	FindByID(context.Context, string, ...string) (*T, error)
	Create(context.Context, ...*T) ([]*T, error)
	Update(context.Context, ...*T) ([]*T, error)
	Upsert(context.Context, ...*T) ([]*T, error)
	Delete(context.Context, ...*T) error
}

// IFindByIDs is a capability a driver may have: looking several records up
// in one query. FindByIDs returns the records among ids that exist within the
// driver's scope, each once, in the order of ids; an id with no record there,
// or one the key's type can't hold, is left out.
//
// Bulk actions use it through FindByIDsOf, and FindByID for each selected row
// otherwise. A driver that embeds a built-in driver inherits its FindByIDs,
// which does not go through a FindByID the outer driver overrides (with a
// check of its own, say): such a driver gets the one query only by
// implementing both methods itself.
type IFindByIDs[T core.Model] interface {
	FindByIDs(ctx context.Context, ids []string, relations ...string) ([]*T, error)
	// LookupDriver returns the driver FindByIDs looks records up for: the
	// driver itself. Promoted from an embedded driver, it names that one.
	LookupDriver() IDriver[T]
}

// FindByIDsOf returns d's one-query lookup when FindByIDs is d's own, that is
// when LookupDriver returns d. A driver embedding another driver has the
// other's, which names the embedded driver instead, and the caller then looks
// each record up with FindByID.
func FindByIDsOf[T core.Model](d IDriver[T]) (IFindByIDs[T], bool) {
	many, ok := d.(IFindByIDs[T])
	if !ok || !sameDriver(many.LookupDriver(), d) {
		return nil, false
	}
	return many, true
}

// sameDriver reports whether a and b are the same driver value.
func sameDriver[T core.Model](a, b IDriver[T]) bool {
	if a == nil || b == nil {
		return false
	}
	va, vb := reflect.ValueOf(a), reflect.ValueOf(b)
	return va.Type() == vb.Type() && va.Comparable() && vb.Comparable() && va.Equal(vb)
}

type Query struct {
	Fields  []Field
	Filters []Filter
	Search  Search
	Sorts   []Sort
	// Offset is clamped to 0 or more. Limit must be at least 1: the built-in
	// drivers treat a smaller value as 1, not as "no limit".
	Offset int
	Limit  int
}

type Field struct {
	Name         string
	Relationship string
}

// Filter is a table filter's name and the values the user picked. A driver
// runs the custom filter registered under Name (WithFilter) when there is one.
// Otherwise the built-in drivers apply the default filter: a record matches
// when its field Name equals one of Values, compared in the field's type
// (text exactly, numbers by value, booleans in their strconv.ParseBool forms,
// such as the "true" a switch filter sends; a driver.Valuer such as
// sql.NullString by the value it stores, NULL matching nothing); a value that
// doesn't fit the type matches nothing. The default refuses, with an error, a field it can't
// compare: one the model doesn't have, a time (a time filter sends the date
// picker's text), or, in the GORM driver, a field through a relation. Those,
// and partial or case-insensitive matches, need a custom filter. A filter
// without values is skipped.
type Filter struct {
	Name   string
	Values []string
	// Exact asks for the default filter even where a custom one is registered
	// under Name. A field's Unique sets it: a custom filter that matches part
	// of the text can't tell whether a value is taken.
	Exact bool
}

func (f Filter) Get() string {
	if len(f.Values) == 0 {
		return ""
	}
	return f.Values[0]
}

func (f Filter) GetAll() []string {
	return append([]string(nil), f.Values...)
}

// IFilterChecker is implemented by a driver that can tell, before any query,
// whether it can apply a filter by name: one with its own query (WithFilter),
// or one on a field it compares by default. A table checks its filters with
// it when its routes are registered.
type IFilterChecker interface {
	CheckFilter(name string) error
}

// IColumnChecker is implemented by a driver that can tell, before any query,
// whether it stores a field of the model: CheckColumn returns an error for one
// it doesn't, such as a gorm:"-" field. A form checks its Unique fields with it
// when its routes are registered.
type IColumnChecker interface {
	CheckColumn(name string) error
}

// legacyRangeSeparator joined a range time filter's dates before they were
// posted as two values ("2026-01-01 to 2026-01-31"); older links still carry
// it.
const legacyRangeSeparator = " to "

// Range returns a range time filter's two dates, which the filter posts as
// two values. One date is a range of that day; a value from an older link
// that joins the two with " to " is split.
func (f Filter) Range() (from, to string, ok bool) {
	values := make([]string, 0, len(f.Values))
	for _, v := range f.Values {
		if v = strings.TrimSpace(v); v != "" {
			values = append(values, v)
		}
	}
	switch len(values) {
	case 1:
		if from, to, cut := strings.Cut(values[0], legacyRangeSeparator); cut {
			return strings.TrimSpace(from), strings.TrimSpace(to), true
		}
		return values[0], values[0], true
	case 2:
		return values[0], values[1], true
	}
	return "", "", false
}

type Search struct {
	Value  string
	Fields []string
}

func (s Search) Field() string {
	if len(s.Fields) == 0 {
		return ""
	}
	return s.Fields[0]
}

type Sort struct {
	Field     string
	Direction Direction
}

type Direction string

const (
	Ascending  Direction = "asc"
	Descending Direction = "desc"
)

func (d Direction) Asc() bool {
	return d == Ascending
}

func (d Direction) Desc() bool {
	return d == Descending
}

func (d Direction) String() string {
	return string(d)
}

type Page[T core.Model] struct {
	Models []T
	Total  int64
}
