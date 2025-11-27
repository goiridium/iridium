package drivers

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"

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

type GormDriver[T core.Model] struct {
	db   *gorm.DB
	name string
}

func NewGormDriver[T core.Model](db *gorm.DB) *GormDriver[T] {
	column.RegisterColumnResolvers[T, GormSearchQuery[T], GormSortQuery[T]]()
	components2.RegisterTextColumnResolvers[T, GormSearchQuery[T], GormSortQuery[T]]()
	components2.RegisterIconColumnResolvers[T, GormSearchQuery[T], GormSortQuery[T]]()
	components2.RegisterBadgeColumnResolvers[T, GormSearchQuery[T], GormSortQuery[T]]()
	components2.RegisterImageColumnResolvers[T, GormSearchQuery[T], GormSortQuery[T]]()
	components2.RegisterCustomColumnResolvers[T, GormSearchQuery[T], GormSortQuery[T]]()
	return &GormDriver[T]{
		db:   db,
		name: "gorm",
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

func (d *GormDriver[T]) GetModelId(model *T) (string, error) {
	if model == nil {
		return "", fmt.Errorf("model is nil")
	}
	// Dereference the pointer to call the interface method on T
	val := *model
	return strconv.FormatUint(uint64(val.GetId()), 10), nil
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
	result := d.db.Model(v).Updates(v)

	if result.Error != nil {
		return nil, result.Error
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

	return v, nil
}

func (d *GormDriver[T]) Delete(v *T) error {
	return d.db.Delete(&v).Error
}

func (d *GormDriver[T]) BulkDelete(vs []T) error {
	d.db.Delete(&vs)
	return nil
}

func (d *GormDriver[T]) FieldQuery(selectRows []string, id string) (map[string]string, error) {
	modelFields := d.GetDBFields()
	var selected []string

	for _, field := range selectRows {
		if modelFields[field] {
			selected = append(selected, field)
		}
	}

	var zero T
	modelType := reflect.TypeOf(zero)
	result := reflect.New(modelType).Interface()

	relationships := d.GetRelationships(selectRows)
	dbQuery := d.db.Select(selected).Where("id = ?", id)

	// Preload each relationship
	for rel := range relationships {
		dbQuery = dbQuery.Preload(rel)
	}

	dbResult := dbQuery.First(result)
	if dbResult.Error != nil {
		return nil, dbResult.Error
	}

	if dbResult.Error != nil {
		return nil, dbResult.Error
	}

	// Populate the form fields with the database values
	data := make(map[string]string)
	for _, field := range selectRows {
		parts := strings.Split(field, ".")
		value := reflect.ValueOf(result).Elem()

		for _, part := range parts {
			if value.Kind() == reflect.Ptr {
				value = value.Elem()
			}
			value = value.FieldByName(part)
			if !value.IsValid() {
				break
			}
		}

		if value.IsValid() {
			data[field] = fmt.Sprintf("%v", value.Interface())
		}
	}
	return data, nil
}

func (d *GormDriver[T]) GetSchema() map[string]driver.FieldDefinition {
	var zero T
	t := reflect.TypeOf(zero)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	schema := make(map[string]driver.FieldDefinition)
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)

		// Skip ignored fields
		if field.PkgPath != "" { // unexported
			continue
		}

		name := field.Name // default to field name
		tag := field.Tag.Get("gorm")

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

		schema[name] = driver.FieldDefinition{
			Name:       name,
			Type:       field.Type.String(),
			Required:   strings.Contains(tag, "not null"),
			Searchable: true,
			Sortable:   true,
			Filterable: true,
		}
	}

	return schema
}

func (d *GormDriver[T]) ValidateData(data map[string]interface{}) error {
	// Implement validation logic based on your needs
	return nil
}

func (d *GormDriver[T]) GetName() string {
	return d.name
}

func (d *GormDriver[T]) GetType() driver.DriverType {
	return driver.DatabaseDriver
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
	modelType := reflect.TypeOf(zero)

	// Result models
	models := make([]T, 0)

	dataQuery := d.db.Model(&zero)
	countQuery := d.db.Model(&zero)

	// Apply filters
	for _, filterData := range requestData.Filters {
		if filterData.Value == "" {
			continue
		}
		// TODO - don't loop
		var f driver.IDriverFilter[T]
		var ok bool
		for _, filter := range filterMap {
			if filter.GetKey() == filterData.Name {
				f = filter
				ok = true
				break
			}
		}
		if !ok {
			continue
		}

		filterContext := &context.FilterQueryContext{
			Name:  filterData.Name,
			Value: filterData.Value,
		}

		// Try to use GORM-specific filter
		fx := f.GetQueryCallback().(GormFilterQuery[T])
		fx(dataQuery, filterContext)
		fx(countQuery, filterContext)
	}

	// Apply Search
	if requestData.Search != "" {
		if len(columns) > 0 {
			orQuery := d.db.Model(modelType)

			first := true
			for _, c := range columns {
				if c.IsSearchable() {
					searchContext := &context.ColumnSearchQueryContext{
						Name:  c.GetKey(),
						Value: requestData.Search,
					}

					// Use GORM-specific query
					var fx GormSearchQuery[T]
					var ok bool
					if c.GetSearchQuery() != nil {
						fx = DefaultSearchQuery
					} else {
						fx, ok = c.GetSearchQuery().(GormSearchQuery[T])
						if !ok {
							return nil, fmt.Errorf("could not type cast gorm search query!", c.GetKey())
						}
					}
					if first {
						fx(orQuery, searchContext)
						first = false
					} else {
						tempQuery := d.db.Model(modelType)
						fx(tempQuery, searchContext)
						orQuery = orQuery.Or(tempQuery)
					}

				}
			}

			if !first {
				dataQuery.Where(orQuery)
				countQuery.Where(orQuery)
			}
		}
	}

	// Apply Sorting
	for _, sortData := range requestData.Sort {
		if sortData.Direction == enum.SORTNONE {
			continue
		}
		var sort driver.IDriverColumn[T]
		var ok bool
		// Todo - could create a map
		for _, c := range columns {
			if c.GetKey() == sortData.Column {
				sort = c
				ok = true
				break
			}
		}

		if !ok {
			continue
		}
		sortContext := &context.ColumnSortQueryContext{
			Name:  sortData.Column,
			Value: sortData.Direction,
		}
		// Use GORM-specific query
		fx := sort.GetSortQuery().(GormSortQuery[T])
		fx(dataQuery, sortContext)
	}

	var totalCount int64
	countQuery.Count(&totalCount)

	offset := requestData.PerPage * (requestData.Page - 1)
	limit := requestData.PerPage

	if err := dataQuery.Offset(offset).Limit(limit).Find(&models).Error; err != nil {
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

// Handle the GORM driver
//func init() {
//	driver.RegisterDriver(
//		"gorm", func(config map[string]interface{}) (interface{}, error) {
//			db, ok := config["db"].(*gorm.DB)
//			if !ok {
//				return nil, fmt.Errorf("gorm driver requires 'db' config parameter")
//			}
//
//			// Return a factory function that creates the actual typed driver
//			return func() interface{} {
//				return &GormDriver[interface{}]{
//					db:   db,
//					name: "gorm",
//				}
//			}, nil
//		},
//	)
//}
