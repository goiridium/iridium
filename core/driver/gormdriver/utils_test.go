package gormdriver_test

import (
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/network/request"
)

type TestColumn[T core.Model] struct {
	Name                       string
	IsSearchableBool           bool
	IsSortableBool             bool
	GetSearchQueryFn           any
	GetSortQueryFn             any
	UsingCustomSearchQueryBool bool
	UsingCustomSortQueryBool   bool
}

func (t *TestColumn[T]) GetKey() string {
	return t.Name
}

func (t *TestColumn[T]) IsSearchable() bool {
	return t.IsSearchableBool
}

func (t *TestColumn[T]) IsSortable() bool {
	return t.IsSortableBool
}

func (t *TestColumn[T]) GetSearchQuery() any {
	return t.GetSearchQueryFn
}

func (t *TestColumn[T]) GetSortQuery() any {
	return t.GetSortQueryFn
}

func (t *TestColumn[T]) UsingCustomSearchQuery() bool {
	return t.UsingCustomSearchQueryBool
}

func (t *TestColumn[T]) UsingCustomSortQuery() bool {
	return t.UsingCustomSortQueryBool
}

func ToDriverColumns[T core.Model](t []TestColumn[T]) []driver.IDriverColumn[T] {
	var columns []driver.IDriverColumn[T]
	for _, c := range t {
		columns = append(columns, &c)
	}
	return columns
}

type TestFilter[T core.Model] struct {
	Name                         string
	DriverName                   string
	QueryCallback                any
	UsingCustomQueryCallbackBool bool
}

func ToDriverFilters[T core.Model](t []TestFilter[T]) []driver.IDriverFilter[T] {
	var filters []driver.IDriverFilter[T]
	for _, f := range t {
		filters = append(filters, &f)
	}
	return filters
}

func (t *TestFilter[T]) GetKey() string {
	return t.Name
}

func (t *TestFilter[T]) GetDriverName() string {
	return t.DriverName
}

func (t *TestFilter[T]) GetQueryCallback() any {
	return t.QueryCallback
}

func (t *TestFilter[T]) UsingCustomQueryCallback() bool {
	return t.UsingCustomQueryCallbackBool
}

func NewColumnContext(request request.TableRequest) *ctxDriver.Column {
	return &ctxDriver.Column{
		Context:      context.NewContext(nil, nil),
		TableRequest: request,
	}
}
