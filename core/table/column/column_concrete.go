package column

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/a-h/templ"
	"gorm.io/gorm"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
)

type ColumConcrete[T core.Model] struct {
	ColumnCellResolvable[T]
	Key            string
	LabelStr       string
	SortableBool   bool
	SearchableBool bool
	WidthStr       string
	AttributesMap  templ.Attributes

	// Driver-specific query functions
	GormSortQueryFn    func(query *gorm.DB, ctx *context.ColumnSortQueryContext)
	GormSearchQueryFn  func(query *gorm.DB, ctx *context.ColumnSearchQueryContext)
	ArraySortQueryFn   func(items []T, ctx *context.ColumnSortQueryContext) []T
	ArraySearchQueryFn func(items []T, ctx *context.ColumnSearchQueryContext) []T
	ApiSortQueryFn     func(params map[string]string, ctx *context.ColumnSortQueryContext)
	ApiSearchQueryFn   func(params map[string]string, ctx *context.ColumnSearchQueryContext)
}

func NewColumn[T core.Model](key string) *ColumConcrete[T] {
	col := &ColumConcrete[T]{
		Key:            key,
		LabelStr:       key,
		SortableBool:   true,
		SearchableBool: false,
		WidthStr:       "w-4",
	}

	// Set default GORM queries
	col.GormSortQueryFn = func(query *gorm.DB, ctx *context.ColumnSortQueryContext) {
		query.Order(ctx.Name + " " + ctx.Value.String())
	}
	col.GormSearchQueryFn = func(query *gorm.DB, ctx *context.ColumnSearchQueryContext) {
		query.Where("\""+ctx.Name+"\""+" LIKE ?", "%"+ctx.Value+"%")
	}

	// Set default array queries
	col.ArraySearchQueryFn = func(items []T, ctx *context.ColumnSearchQueryContext) []T {
		var filtered []T
		searchLower := strings.ToLower(ctx.Value)

		for _, item := range items {
			itemValue := reflect.ValueOf(item)
			if itemValue.Kind() == reflect.Ptr {
				itemValue = itemValue.Elem()
			}

			field := itemValue.FieldByName(ctx.Name)
			if field.IsValid() {
				fieldStr := strings.ToLower(fmt.Sprintf("%v", field.Interface()))
				if strings.Contains(fieldStr, searchLower) {
					filtered = append(filtered, item)
				}
			}
		}

		return filtered
	}

	col.ArraySortQueryFn = func(items []T, ctx *context.ColumnSortQueryContext) []T {
		// Return as-is, let the driver handle sorting
		return items
	}

	// Set default API queries
	col.ApiSearchQueryFn = func(params map[string]string, ctx *context.ColumnSearchQueryContext) {
		params[ctx.Name+"_search"] = ctx.Value
	}

	col.ApiSortQueryFn = func(params map[string]string, ctx *context.ColumnSortQueryContext) {
		params["sort"] = ctx.Name
		params["order"] = ctx.Value.String()
	}

	return col
}

func (bc *ColumConcrete[T]) GetKey() string {
	return bc.Key
}

func (bc *ColumConcrete[T]) GetLabel() string {
	return bc.LabelStr
}

func (bc *ColumConcrete[T]) GetWidth() string {
	return bc.WidthStr
}

func (bc *ColumConcrete[T]) GetAttributes() templ.Attributes {
	return bc.AttributesMap
}

func (bc *ColumConcrete[T]) IsSearchable() bool {
	return bc.SearchableBool
}

func (bc *ColumConcrete[T]) IsSortable() bool {
	return bc.SortableBool
}

// GORM query getters
func (bc *ColumConcrete[T]) GetGormSearchQuery() func(query *gorm.DB, ctx *context.ColumnSearchQueryContext) {
	return bc.GormSearchQueryFn
}

func (bc *ColumConcrete[T]) GetGormSortQuery() func(query *gorm.DB, ctx *context.ColumnSortQueryContext) {
	return bc.GormSortQueryFn
}

// Array query getters
func (bc *ColumConcrete[T]) GetArraySearchQuery() func(items []T, ctx *context.ColumnSearchQueryContext) []T {
	return bc.ArraySearchQueryFn
}

func (bc *ColumConcrete[T]) GetArraySortQuery() func(items []T, ctx *context.ColumnSortQueryContext) []T {
	return bc.ArraySortQueryFn
}

// API query getters
func (bc *ColumConcrete[T]) GetApiSearchQuery() func(params map[string]string, ctx *context.ColumnSearchQueryContext) {
	return bc.ApiSearchQueryFn
}

func (bc *ColumConcrete[T]) GetApiSortQuery() func(params map[string]string, ctx *context.ColumnSortQueryContext) {
	return bc.ApiSortQueryFn
}

// Resolver

func (bc *ColumConcrete[T]) Resolve(ctx *context.TableCellContext[T]) *ColumnInstance[T] {
	return bootstrap.MustResolveConcreteWithContext[*ColumConcrete[T], *ColumnInstance[T], *context.TableCellContext[T]](
		ctx, resolvers.BaseColumnResolver, bc,
	)
}
