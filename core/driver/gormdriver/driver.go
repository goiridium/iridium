package gormdriver

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"

	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/logger"
)

type GormGlobalQuery[T core.Model] = func(query *gorm.DB)
type GormFilterQuery[T core.Model] = func(query *gorm.DB, ctx *context.FilterQueryContext)
type GormSortQuery[T core.Model] = func(query *gorm.DB, ctx *ctxDriver.ColumnSortQueryContext)
type GormSearchQuery[T core.Model] = func(query *gorm.DB, ctx *ctxDriver.ColumnSearchQueryContext)

var DefaultSearchQuery = func(query *gorm.DB, ctx *ctxDriver.ColumnSearchQueryContext) {
	query.Or(query.Where(ctx.Name+" LIKE ?", "%"+ctx.Value+"%"))
}
var DefaultSortQuery = func(query *gorm.DB, ctx *ctxDriver.ColumnSortQueryContext) {
	query.Order(ctx.Name + " " + ctx.Value.String())
}

func (d *GormDriver[T]) GlobalQuery(fn GormGlobalQuery[T]) *GormDriver[T] {
	d.globalQueryFn = fn
	return d
}

func (d *GormDriver[T]) ListQuery(columns []driver.IDriverColumn[T], filters []driver.IDriverFilter[T], ctx *ctxDriver.ColumnContext) (*driver.ListQueryResult[T], error) {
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

			fieldValue := d.getNestedFieldValue(modelValue, colName)
			var strValue string

			if fieldValue.IsValid() && fieldValue.CanInterface() {
				// TODO - apply state callback here...
				// Standard GORM models often use pointers for relationships
				val := fieldValue.Interface()
				if fieldValue.Kind() == reflect.Ptr && !fieldValue.IsNil() {
					val = fieldValue.Elem().Interface()
				}

				strValue = fmt.Sprintf("%v", val)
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

func (d *GormDriver[T]) FindByID(id string, relations ...string) (*T, error) {
	// _, err := strconv.Atoi(id)
	// if err == nil {
	//	return nil, err
	// }
	var result T
	query := d.db.Model(&result)
	if d.globalQueryFn != nil {
		d.globalQueryFn(query)
	}

	if len(relations) > 0 {
		for _, rel := range relations {
			// Check if the developer already handled this in GlobalQuery
			_, isPreloaded := query.Statement.Preloads[rel]
			var isJoined bool
			for _, i := range query.Statement.Joins {
				if i.Name == rel {
					isJoined = true
					break
				}
			}

			// Only auto-preload if it's not already there
			if !isPreloaded && !isJoined {
				query = query.Preload(rel)
			}
		}
	}

	tableName := d.db.NamingStrategy.TableName(reflect.TypeOf(result).Name())
	err := query.Where(fmt.Sprintf("%s.id = ?", tableName), id).First(&result).Error
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (d *GormDriver[T]) Create(v *T) (*T, error) {
	var zero T
	query := d.db.Model(&zero)
	if d.globalQueryFn != nil {
		d.globalQueryFn(query)
	}
	err := query.Create(v).Error
	if err != nil {
		return nil, err
	}
	d.AfterSaveCallback(v)
	return v, nil
}

func (d *GormDriver[T]) Update(v *T) (*T, error) {
	// Perform the update
	var zero T
	query := d.db.Model(&zero)
	if d.globalQueryFn != nil {
		d.globalQueryFn(query)
	}
	tableName := query.NamingStrategy.TableName(reflect.TypeOf(zero).Name())
	result := query.Where(fmt.Sprintf("%s.id = ?", tableName), core.GetID(v)).Updates(v)
	if result.Error != nil {
		return nil, result.Error
	}

	// reload V
	if err := query.First(v, core.GetID(v)).Error; err != nil {
		return nil, err
	}

	return v, nil
}

func (d *GormDriver[T]) Upsert(v *T) (*T, error) {
	var zero T
	query := d.db.Model(&zero)
	if d.globalQueryFn != nil {
		d.globalQueryFn(query)
	}
	err := query.Clauses(clause.OnConflict{
		UpdateAll: true,
	}).Create(v).Error

	if err != nil {
		return nil, err
	}

	// Reload V
	if err := query.First(v, core.GetID(v)).Error; err != nil {
		return nil, err
	}

	return v, nil
}

func (d *GormDriver[T]) Delete(v *T) error {
	var zero T
	query := d.db.Model(&zero)
	if d.globalQueryFn != nil {
		d.globalQueryFn(query)
	}
	return query.Delete(v).Error
}

func (d *GormDriver[T]) BulkDelete(vs []T) error {
	var zero T
	query := d.db.Model(&zero)
	if d.globalQueryFn != nil {
		d.globalQueryFn(query)
	}
	return query.Delete(&vs).Error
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
		if strings.Contains(c, ".") {
			relations.Add(strings.Split(c, ".")[0])
		}
	}
	return relations
}

func (d *GormDriver[T]) QueryBuilder(columns []driver.IDriverColumn[T], filterMap []driver.IDriverFilter[T], ctx *ctxDriver.ColumnContext) (*QueryResult[T], error) {
	requestData := ctx.TableRequest
	var zero T

	// Base query will be used for data fetching and counting.
	query := d.db.Model(&zero)

	columnKeys := make([]string, len(columns))
	for i, col := range columns {
		columnKeys[i] = col.GetKey()
	}

	if d.globalQueryFn != nil {
		d.globalQueryFn(query)
	}

	// Preload any relationships based on the request columns
	// We want to allow devs who specify a preload or join to be able to override our auto-magical joins however.
	// It's their responsibility then to be aware of null/default values.
	relations := d.GetRelationships(columnKeys)
	for _, rel := range relations.ToSlice() {
		// Check if the developer already handled this in GlobalQuery
		_, isPreloaded := query.Statement.Preloads[rel]
		var isJoined bool
		for _, i := range query.Statement.Joins {
			if i.Name == rel {
				isJoined = true
				break
			}
		}

		// Only auto-preload if it's not already there
		if !isPreloaded && !isJoined {
			query = query.Preload(rel)
		}
	}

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

			searchContext := &ctxDriver.ColumnSearchQueryContext{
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

		sortContext := &ctxDriver.ColumnSortQueryContext{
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

func (d *GormDriver[T]) getNestedFieldValue(modelValue reflect.Value, colName string) reflect.Value {
	parts := strings.Split(colName, ".")
	current := modelValue

	for _, part := range parts {
		if current.Kind() == reflect.Ptr {
			if current.IsNil() {
				return reflect.Value{}
			}
			current = current.Elem()
		}

		if current.Kind() != reflect.Struct {
			return reflect.Value{}
		}

		current = current.FieldByName(part)
		if !current.IsValid() {
			return reflect.Value{}
		}
	}
	return current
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
