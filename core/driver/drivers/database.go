package drivers

import (
	"fmt"
	"net/url"
	"reflect"
	"strconv"
	"strings"

	"gorm.io/gorm"

	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/util"
)

type GormDriver[T any] struct {
	db   *gorm.DB
	name string
}

func NewGormDriver[T any](db *gorm.DB) *GormDriver[T] {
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
	// Get reflection value of the model
	modelValue := reflect.ValueOf(model)

	// Handle pointer types
	if modelValue.Kind() == reflect.Ptr {
		if modelValue.IsNil() {
			return "", fmt.Errorf("model is nil")
		}
		modelValue = modelValue.Elem()
	}

	// Get the ID field
	// TODO - gorm can specify IDs directly... Not just by name
	idField := modelValue.FieldByNameFunc(func(s string) bool {
		return strings.EqualFold(s, "ID")
	})
	if !idField.IsValid() {
		return "", fmt.Errorf("ID field not found")
	}

	if !idField.CanInterface() {
		return "", fmt.Errorf("cannot access ID field")
	}

	// Convert ID to string based on its type
	switch id := idField.Interface().(type) {
	case uint:
		return strconv.FormatUint(uint64(id), 10), nil
	case uint64:
		return strconv.FormatUint(id, 10), nil
	case int64:
		return strconv.FormatInt(id, 10), nil
	case int:
		return strconv.Itoa(id), nil
	case string:
		return id, nil
	default:
		// Fallback to fmt.Sprintf for other types
		return fmt.Sprintf("%v", id), nil
	}
}
func (d *GormDriver[T]) FindByID(id string) (*T, error) {
	// _, err := strconv.Atoi(id)
	// if err == nil {
	//	return nil, err
	// }
	var result T
	err := d.db.Where("id = ?", id).First(&result).Error
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (d *GormDriver[T]) FindByIDRaw(id string) (map[string][]string, error) {
	model, err := d.FindByID(id)
	if err != nil {
		return nil, err
	}
	var value url.Values
	value, err = util.StructToURLValues[T](*model)
	if err != nil {
		return nil, err
	}
	return value, nil
}

func (d *GormDriver[T]) Create(data map[string]interface{}) (*T, error) {
	var result T

	// Use reflection to populate the struct
	resultValue := reflect.ValueOf(&result).Elem()
	for key, value := range data {
		field := resultValue.FieldByName(key)
		if field.IsValid() && field.CanSet() {
			// Convert value to appropriate type
			if field.Type() == reflect.TypeOf(value) {
				field.Set(reflect.ValueOf(value))
			} else {
				// Handle type conversion if needed
				convertedValue := reflect.ValueOf(value).Convert(field.Type())
				field.Set(convertedValue)
			}
		}
	}

	err := d.db.Create(&result).Error
	if err != nil {
		return nil, err
	}

	return &result, nil
}

func (d *GormDriver[T]) Update(id string, data map[string]interface{}) (*T, error) {
	var result T

	err := d.db.Where("id = ?", id).First(&result).Error
	if err != nil {
		return nil, err
	}

	err = d.db.Model(&result).Updates(data).Error
	if err != nil {
		return nil, err
	}

	return &result, nil
}

func (d *GormDriver[T]) Delete(id string) error {
	var result T
	return d.db.Where("id = ?", id).Delete(&result).Error
}

func (d *GormDriver[T]) BulkDelete(ids []string) error {
	var result T
	return d.db.Where("id IN ?", ids).Delete(&result).Error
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

	// QueryFn the database for a single record by ID
	dbResult := d.db.Select(selected).Where("id = ?", id).First(result)

	if dbResult.Error != nil {
		return nil, dbResult.Error
	}

	// Use reflection to get the values from the result
	resultValue := reflect.ValueOf(result).Elem()

	// Populate the form fields with the database values
	data := make(map[string]string)
	for _, field := range selected {
		fieldValue := resultValue.FieldByName(field)
		if fieldValue.IsValid() {
			strValue := fmt.Sprintf("%v", fieldValue.Interface())
			data[field] = strValue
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

type QueryResult[T any] struct {
	Models []T
	Count  int64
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

		filterContext := context.FilterQueryContext{
			Name:  filterData.Name,
			Value: filterData.Value,
		}

		// Try to use GORM-specific filter
		if gormFilter, ok := f.(driver.IGormFilters[T]); ok {
			if filterQuery := gormFilter.GetGormQuery(); filterQuery != nil {
				filterQuery(dataQuery, filterContext)
				filterQuery(countQuery, filterContext)
			}
		}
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
					if gormQuery := c.GetGormSearchQuery(); gormQuery != nil {
						if first {
							gormQuery(orQuery, searchContext)
							first = false
						} else {
							tempQuery := d.db.Model(modelType)
							gormQuery(tempQuery, searchContext)
							orQuery = orQuery.Or(tempQuery)
						}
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
		if sortQuery := sort.GetGormSortQuery(); sortQuery != nil {
			sortQuery(dataQuery, sortContext)
		}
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
func init() {
	driver.RegisterDriver(
		"gorm", func(config map[string]interface{}) (interface{}, error) {
			db, ok := config["db"].(*gorm.DB)
			if !ok {
				return nil, fmt.Errorf("gorm driver requires 'db' config parameter")
			}

			// Return a factory function that creates the actual typed driver
			return func() interface{} {
				return &GormDriver[interface{}]{
					db:   db,
					name: "gorm",
				}
			}, nil
		},
	)
}
