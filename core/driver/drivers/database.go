package drivers

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"sync"

	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/table/column"
	components2 "github.com/iridiumgo/iridium/core/table/column/components"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/logger"
)

type GormFilterQuery[T core.Model] = func(query *gorm.DB, ctx *context.FilterQueryContext)
type GormSortQuery[T core.Model] = func(query *gorm.DB, ctx *context.ColumnSortQueryContext)
type GormSearchQuery[T core.Model] = func(query *gorm.DB, ctx *context.ColumnSearchQueryContext)

var DefaultSearchQuery = func(query *gorm.DB, ctx *context.ColumnSearchQueryContext) {
	query.Or(query.Where(ctx.Name+" LIKE ?", "%"+ctx.Value+"%"))
}
var DefaultSortQuery = func(query *gorm.DB, ctx *context.ColumnSortQueryContext) {
	query.Order(ctx.Name + " " + ctx.Value.String())
}

type GormDriver[T core.Model] struct {
	db   *gorm.DB
	name string
}

type DriverRegistry struct {
	db      *gorm.DB
	drivers map[reflect.Type]any // Stores *GormDriver[T] hidden as 'any'
	mu      sync.RWMutex
}

// Global singleton instance
var (
	GlobalRegistry *DriverRegistry
	once           sync.Once
)

// 2. Initialize the Registry (call this in main.go)
func SetGlobalDB(db *gorm.DB) {
	once.Do(func() {
		GlobalRegistry = &DriverRegistry{
			db:      db,
			drivers: make(map[reflect.Type]any),
		}
	})
}

// 3. Get (The Singleton Fetcher)
// Usage: driver := drivers.Get[models.User]()
func Get[T any]() *GormDriver[T] {
	if GlobalRegistry == nil || GlobalRegistry.db == nil {
		panic("GlobalRegistry is not initialized. Call SetGlobalDB() first.")
	}

	modelType := reflect.TypeOf((*T)(nil)).Elem()

	// A. Try to read (Read Lock)
	GlobalRegistry.mu.RLock()
	if driver, ok := GlobalRegistry.drivers[modelType]; ok {
		GlobalRegistry.mu.RUnlock()
		return driver.(*GormDriver[T])
	}
	GlobalRegistry.mu.RUnlock()

	// B. Create if missing (Write Lock)
	GlobalRegistry.mu.Lock()
	defer GlobalRegistry.mu.Unlock()

	// Double-check locking to prevent race conditions
	if driver, ok := GlobalRegistry.drivers[modelType]; ok {
		return driver.(*GormDriver[T])
	}

	// Create the standard GormDriver for this type
	newDriver := NewGormDriver[T](GlobalRegistry.db)
	GlobalRegistry.drivers[modelType] = newDriver

	column.RegisterColumnResolvers[T, GormSearchQuery[T], GormSortQuery[T]]()
	components2.RegisterTextColumnResolvers[T, GormSearchQuery[T], GormSortQuery[T]]()
	components2.RegisterIconColumnResolvers[T, GormSearchQuery[T], GormSortQuery[T]]()
	components2.RegisterBadgeColumnResolvers[T, GormSearchQuery[T], GormSortQuery[T]]()
	components2.RegisterImageColumnResolvers[T, GormSearchQuery[T], GormSortQuery[T]]()
	components2.RegisterCustomColumnResolvers[T, GormSearchQuery[T], GormSortQuery[T]]()

	return newDriver
}

func NewGormDriver[T core.Model](db *gorm.DB) *GormDriver[T] {

	if gd != nil {
		gd = &GormDriver[T]{
			db:   db,
			name: "gorm",
		}
		return gd
	}

}

func (d *GormDriver[T]) ListQuery(columns []driver.IDriverColumn[T], filters []driver.IDriverFilter[T], ctx *context.ColumnContext) (*driver.ListQueryResult[T], error) {
	rawColumns, idColumnExists := d.getRawColumns(columns)

	// QueryFn the database
	perPage := ctx.TableRequest.PerPage
	queryBuilderResult, err := d.QueryBuilder(columns, filters, ctx)
	if err != nil {
		return nil, err
	}

	// Prepare the final result structure
	queryResult := &driver.ListQueryResult[T]{
		Columns: rawColumns,
		Rows:    make([]driver.ListQueryResultRow[T], 0),
		Count:   queryBuilderResult.Count,
		Page:    int64(ctx.TableRequest.Page),
		Limit:   perPage,
	}

	// Use reflection to iterate through the results
	for _, model := range queryBuilderResult.Models {
		var rowData []string
		var rowID string

		// Get reflection value of the model
		modelValue := reflect.ValueOf(model)

		// Handle pointer types
		if modelValue.Kind() == reflect.Ptr {
			if modelValue.IsNil() {
				continue // Skip nil pointers
			}
			modelValue = modelValue.Elem()
		}

		// Get the ID
		idField := modelValue.FieldByName("ID")
		if idField.IsValid() && idField.CanInterface() {
			if id, ok := idField.Interface().(uint); ok {
				rowID = strconv.FormatUint(uint64(id), 10)
			} else {
				// Handle cases where ID might be int, int64 etc.
				if id64, ok := idField.Interface().(int64); ok {
					rowID = strconv.FormatInt(id64, 10)
				} else if idInt, ok := idField.Interface().(int); ok {
					rowID = strconv.Itoa(idInt)
				}
			}
		}

		// Get data for other columns in the order they were queried
		// var columnInstances = make([]column.IColumnInstance[T], 0)
		for _, colName := range rawColumns {
			if colName == "ID" && !idColumnExists {
				continue
			}

			fieldValue := modelValue.FieldByName(colName)
			var strValue string

			if fieldValue.IsValid() && fieldValue.CanInterface() {
				// Apply state callback if it exists for this column
				// if _, ok := columns.Get(colName); ok {
				// callback := c.GetProcessValue()
				// if callback != nil {
				// 	processedValue := callback(model, fieldValue.Interface(), *ctx)
				// 	strValue = fmt.Sprintf("%v", processedValue)
				// } else {
				strValue = fmt.Sprintf("%v", fieldValue.Interface())
				// }
				// } else {
				// 	strValue = fmt.Sprintf("%v", fieldValue.Interface())
				// }
			} else {
				strValue = ""
			}
			rowData = append(rowData, strValue)

			// // Resolve the column instance
			// currentConcreteColumn, _ := columns.Get(colName)
			// tableCellContext := &context.TableCellContext[T]{
			// 	ColumnContext: *ctx,
			// 	Value:         strValue,
			// 	Model:         &model,
			// }
			// columnInstances = append(
			// 	columnInstances,
			// 	currentConcreteColumn.Resolve(tableCellContext),
			// )
		}

		queryResult.Rows = append(
			queryResult.Rows, driver.ListQueryResultRow[T]{
				ID:    rowID,
				Data:  rowData,
				Model: model,
			},
		)
	}

	logger.Debug("%v", queryResult)
	return queryResult, nil
}

func (d *GormDriver[T]) FindByID(id string) (*T, error) {
	// _, err := strconv.Atoi(id)
	// if err == nil {
	//	return nil, err
	// }
	var result T
	// TODO - need .Preload("User") or any other model to allow for relationships
	err := d.db.Where("id = ?", id).First(&result).Error
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (d *GormDriver[T]) Create(v *T) (*T, error) {
	err := d.db.Create(v).Error
	if err != nil {
		return nil, err
	}

	return v, nil
}

func (d *GormDriver[T]) Update(v *T) (*T, error) {
	// 1. Perform the update
	result := d.db.Model(v).Where("id = ?", (*v).GetId()).Updates(v)
	if result.Error != nil {
		return nil, result.Error
	}

	// reload V
	if err := d.db.First(v, (*v).GetId()).Error; err != nil {
		return nil, err
	}

	return v, nil
}

func (d *GormDriver[T]) Upsert(v *T) (*T, error) {
	err := d.db.Clauses(clause.OnConflict{
		UpdateAll: true,
	}).Create(v).Error

	if err != nil {
		return nil, err
	}

	// Reload V
	if err := d.db.First(v, (*v).GetId()).Error; err != nil {
		return nil, err
	}

	return v, nil
}

func (d *GormDriver[T]) Delete(v *T) error {
	return d.db.Delete(v).Error
}

func (d *GormDriver[T]) BulkDelete(vs []T) error {
	return d.db.Delete(&vs).Error
}

func (d *GormDriver[T]) GetName() string {
	return d.name
}

func (d *GormDriver[T]) getRawColumns(columns []driver.IDriverColumn[T]) ([]string, bool) {
	var rawColumns []string
	idColumnExists := false
	for _, c := range columns {
		if c.GetKey() == "ID" {
			idColumnExists = true
		}
		rawColumns = append(rawColumns, c.GetKey())
	}

	if !idColumnExists {
		rawColumns = append([]string{"ID"}, rawColumns...)
	}
	return rawColumns, idColumnExists
}

type QueryResult[T core.Model] struct {
	Models []T
	Count  int64
}

func (d *GormDriver[T]) GetRelationships(columns []string) collections.Set[string] {
	relations := collections.SetOf[string]()
	for _, c := range columns {
		if strings.Contains(".", c) {
			relations.Add(strings.Split(c, ".")[0])
		}
	}
	return relations
}

func (d *GormDriver[T]) QueryBuilder(columns []driver.IDriverColumn[T], filterMap []driver.IDriverFilter[T], ctx *context.ColumnContext) (*QueryResult[T], error) {
	requestData := ctx.TableRequest
	var zero T

	// Base query will be used for data fetching and counting.
	query := d.db.Model(&zero)

	// TODO - this could possible be done from the start rather than here.
	fMap := make(map[string]driver.IDriverFilter[T], len(filterMap))
	for _, f := range filterMap {
		fMap[f.GetKey()] = f
	}

	colMap := make(map[string]driver.IDriverColumn[T], len(columns))
	for _, c := range columns {
		colMap[c.GetKey()] = c
	}

	// Apply filtering
	for _, filterData := range requestData.Filters {
		if filterData.Value == "" {
			continue
		}

		f, exists := fMap[filterData.Name]
		if !exists {
			continue
		}
		// If a custom query callback wasn't requested, skip this column
		if f.UsingCustomQueryCallback() == false {
			continue
		}

		filterContext := &context.FilterQueryContext{
			Name:  filterData.Name,
			Value: filterData.Value,
		}

		// Apply directly to the single query instance

		fx, ok := f.GetQueryCallback().(GormFilterQuery[T])
		if !ok {
			logger.Assert("You've misconfigured your filter query callback! Your callback must EXACTLY match your definition.")
			continue
		}
		fx(query, filterContext)
	}

	// Apply searching
	if requestData.Search != "" && len(columns) > 0 {
		// Create a standalone group for the OR conditions
		searchGroup := d.db.Model(&zero)
		isFirst := true

		for _, c := range columns {
			if !c.IsSearchable() {
				continue
			}

			searchContext := &context.ColumnSearchQueryContext{
				Name:  c.GetKey(),
				Value: requestData.Search,
			}

			var fx GormSearchQuery[T]
			if c.UsingCustomSearchQuery() {
				var ok bool
				fx, ok = c.GetSearchQuery().(GormSearchQuery[T])
				if !ok {
					fx = DefaultSearchQuery
					logger.Assert("You've misconfigured your search query callback! Falling back to default search query implementation. Your callback must EXACTLY match your definition")
				}
			} else {
				fx = DefaultSearchQuery
			}

			// Build an or chain
			if isFirst {
				fx(searchGroup, searchContext)
				isFirst = false
			} else {
				// We need a fresh DB instance for the .Or() to avoid pollution
				tempQuery := d.db.Model(&zero)
				fx(tempQuery, searchContext)
				searchGroup = searchGroup.Or(tempQuery)
			}
		}
		// Merge the Search Group into the main query
		if !isFirst {
			query.Where(searchGroup)
		}
	}

	// Apply sorting
	for _, sortData := range requestData.Sort {
		if sortData.Direction == enum.SORTNONE {
			continue
		}

		sortCol, exists := colMap[sortData.Column]
		if !exists {
			continue
		}

		sortContext := &context.ColumnSortQueryContext{
			Name:  sortData.Column,
			Value: sortData.Direction,
		}

		var fx GormSortQuery[T]
		if sortCol.UsingCustomSortQuery() {
			var ok bool
			fx, ok = sortCol.GetSortQuery().(GormSortQuery[T])
			if !ok {
				logger.Assert("You've misconfigured your sort query callback! Falling back to default sort query implementation. Your callback must EXACTLY match your definition")
				fx = DefaultSortQuery
			}
		} else {
			fx = DefaultSortQuery
		}
		fx(query, sortContext)
	}

	// get the count
	var totalCount int64
	if err := query.Count(&totalCount).Error; err != nil {
		return nil, err
	}

	// get the actual data
	models := make([]T, 0)
	offset := requestData.PerPage * (requestData.Page - 1)

	err := query.Offset(offset).Limit(requestData.PerPage).Find(&models).Error
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %w", err)
	}

	return &QueryResult[T]{
		Models: models,
		Count:  totalCount,
	}, nil
}
func (d *GormDriver[T]) GetDBFields() map[string]bool {
	var zero T
	t := reflect.TypeOf(zero)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	fields := map[string]bool{}
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)

		// Skip ignored fields
		if field.PkgPath != "" { // unexported
			continue
		}

		tag := field.Tag.Get("gorm")
		name := field.Name // default to field name

		// If custom column name is set
		if strings.Contains(tag, "column:") {
			parts := strings.Split(tag, ";")
			for _, part := range parts {
				if strings.HasPrefix(part, "column:") {
					name = strings.TrimPrefix(part, "column:")
					break
				}
			}
		}

		fields[name] = true
	}
	return fields
}

func (d *GormDriver[T]) SupportsFiltering() bool {
	return true
}

func (d *GormDriver[T]) SupportsSorting() bool {
	return true
}

func (d *GormDriver[T]) SupportsSearching() bool {
	return true
}
