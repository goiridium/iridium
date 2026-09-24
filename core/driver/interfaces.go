package driver

import (
	"context"
	"errors"

	"github.com/iridiumgo/iridium/core"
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

type Filter struct {
	Name   string
	Values []string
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
