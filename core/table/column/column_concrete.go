package column

import (
	"fmt"
	"reflect"
	"strings"

	"github.com/a-h/templ"
	"gorm.io/gorm"

	"github.com/iridiumgo/iridium/core/context"
)

type ColumConcrete struct {
	Key            string
	LabelStr       string
	SortableBool   bool
	SearchableBool bool
	WidthStr       string
	AttributesMap  templ.Attributes

	// Driver-specific query functions
	GormSortQueryFn    func(query *gorm.DB, ctx *context.ColumnSortQueryContext)
	GormSearchQueryFn  func(query *gorm.DB, ctx *context.ColumnSearchQueryContext)
	ArraySortQueryFn   func(items []interface{}, ctx *context.ColumnSortQueryContext) []interface{}
	ArraySearchQueryFn func(items []interface{}, ctx *context.ColumnSearchQueryContext) []interface{}
	ApiSortQueryFn     func(params map[string]string, ctx *context.ColumnSortQueryContext)
	ApiSearchQueryFn   func(params map[string]string, ctx *context.ColumnSearchQueryContext)
}

func NewColumn(key string) *ColumConcrete {
	col := &ColumConcrete{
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
	col.ArraySearchQueryFn = func(items []interface{}, ctx *context.ColumnSearchQueryContext) []interface{} {
		var filtered []interface{}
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

	col.ArraySortQueryFn = func(items []interface{}, ctx *context.ColumnSortQueryContext) []interface{} {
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

func (bc *ColumConcrete) GetKey() string {
	return bc.Key
}

func (bc *ColumConcrete) GetLabel() string {
	return bc.LabelStr
}

func (bc *ColumConcrete) GetSortable() bool {
	return bc.SortableBool
}

func (bc *ColumConcrete) GetSearchable() bool {
	return bc.SearchableBool
}

func (bc *ColumConcrete) GetWidth() string {
	return bc.WidthStr
}

func (bc *ColumConcrete) GetAttributes() templ.Attributes {
	return bc.AttributesMap
}

// GORM query getters
func (bc *ColumConcrete) GetGormSearchQuery() func(query *gorm.DB, ctx *context.ColumnSearchQueryContext) {
	return bc.GormSearchQueryFn
}

func (bc *ColumConcrete) GetGormSortQuery() func(query *gorm.DB, ctx *context.ColumnSortQueryContext) {
	return bc.GormSortQueryFn
}

// Array query getters
func (bc *ColumConcrete) GetArraySearchQuery() func(items []interface{}, ctx *context.ColumnSearchQueryContext) []interface{} {
	return bc.ArraySearchQueryFn
}

func (bc *ColumConcrete) GetArraySortQuery() func(items []interface{}, ctx *context.ColumnSortQueryContext) []interface{} {
	return bc.ArraySortQueryFn
}

// API query getters
func (bc *ColumConcrete) GetApiSearchQuery() func(params map[string]string, ctx *context.ColumnSearchQueryContext) {
	return bc.ApiSearchQueryFn
}

func (bc *ColumConcrete) GetApiSortQuery() func(params map[string]string, ctx *context.ColumnSortQueryContext) {
	return bc.ApiSortQueryFn
}
