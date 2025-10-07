package drivers

import (
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"strings"

	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/table/column"
	"github.com/iridiumgo/iridium/core/table/filter"
	"github.com/iridiumgo/iridium/core/util"
)

type ArrayDriver[T any] struct {
	data    []T
	name    string
	nextID  int64
	idField string
}

func NewArrayDriver[T any](data []T) *ArrayDriver[T] {
	maxID := int64(0)
	// Find the highest ID in existing data
	for _, item := range data {
		itemValue := reflect.ValueOf(item)
		if itemValue.Kind() == reflect.Ptr {
			itemValue = itemValue.Elem()
		}
		idField := itemValue.FieldByName("ID")
		if idField.IsValid() {
			if id, ok := idField.Interface().(uint); ok {
				if int64(id) > maxID {
					maxID = int64(id)
				}
			}
		}
	}

	return &ArrayDriver[T]{
		data:    data,
		name:    "array",
		nextID:  maxID + 1,
		idField: "ID",
	}
}

func (d *ArrayDriver[T]) ListQuery(columns collections.OrderedMap[string, column.IColumn], filters collections.OrderedMap[string, filter.IFilters], ctx *context.ColumnContext) (*driver.ListQueryResult, error) {
	rawColumns, idColumnExists := d.getRawColumns(columns.Values())

	// Start with all data
	filteredData := d.data

	// Apply filters
	filteredData = d.applyFilters(filteredData, filters, ctx)

	// Apply search
	filteredData = d.applySearch(filteredData, columns, ctx)

	// Apply sorting
	filteredData = d.applySorting(filteredData, columns, ctx)

	totalCount := len(filteredData)

	// Apply pagination
	paginatedData := d.applyPagination(filteredData, ctx)

	result := &driver.ListQueryResult{
		Columns: rawColumns,
		Rows:    make([]driver.ListQueryResultRow, 0),
		Count:   int64(totalCount),
		Page:    int64(ctx.TableRequest.Page),
		Limit:   ctx.TableRequest.PerPage,
	}

	// Convert to result format
	for _, item := range paginatedData {
		row := d.convertToRow(item, rawColumns, idColumnExists)
		result.Rows = append(result.Rows, row)
	}

	return result, nil
}

func (d *ArrayDriver[T]) FindByID(id string) (*T, error) {
	for i := range d.data {
		item := d.data[i]
		itemValue := reflect.ValueOf(item)
		if itemValue.Kind() == reflect.Ptr {
			itemValue = itemValue.Elem()
		}

		idField := itemValue.FieldByName("ID")
		if idField.IsValid() {
			itemID := fmt.Sprintf("%v", idField.Interface())
			if itemID == id {
				return &d.data[i], nil
			}
		}
	}
	return nil, fmt.Errorf("item with ID %s not found", id)
}

func (d *ArrayDriver[T]) FindByIDRaw(id string) (map[string][]string, error) {
	model, err := d.FindByID(id)
	if err != nil {
		return nil, err
	}
	value, err := util.StructToURLValues(*model)
	if err != nil {
		return nil, err
	}
	return value, nil
}

func (d *ArrayDriver[T]) Create(data map[string]interface{}) (*T, error) {
	var result T

	// Use reflection to populate the struct
	resultValue := reflect.ValueOf(&result).Elem()
	for key, value := range data {
		field := resultValue.FieldByName(key)
		if field.IsValid() && field.CanSet() {
			// Handle type conversion
			valueReflect := reflect.ValueOf(value)
			if valueReflect.Type().ConvertibleTo(field.Type()) {
				field.Set(valueReflect.Convert(field.Type()))
			} else {
				field.Set(valueReflect)
			}
		}
	}

	// Generate ID if not provided
	if _, hasID := data["ID"]; !hasID {
		idField := resultValue.FieldByName("ID")
		if idField.IsValid() && idField.CanSet() {
			idField.Set(reflect.ValueOf(uint(d.nextID)))
			d.nextID++
		}
	}

	// Add to slice
	d.data = append(d.data, result)

	return &result, nil
}

func (d *ArrayDriver[T]) Update(id string, data map[string]interface{}) (*T, error) {
	for i := range d.data {
		item := d.data[i]
		itemValue := reflect.ValueOf(item)
		if itemValue.Kind() == reflect.Ptr {
			itemValue = itemValue.Elem()
		}

		idField := itemValue.FieldByName("ID")
		if idField.IsValid() {
			itemID := fmt.Sprintf("%v", idField.Interface())
			if itemID == id {
				// Update the item
				itemValue := reflect.ValueOf(&d.data[i]).Elem()

				for key, value := range data {
					field := itemValue.FieldByName(key)
					if field.IsValid() && field.CanSet() {
						valueReflect := reflect.ValueOf(value)
						if valueReflect.Type().ConvertibleTo(field.Type()) {
							field.Set(valueReflect.Convert(field.Type()))
						} else {
							field.Set(valueReflect)
						}
					}
				}

				return &d.data[i], nil
			}
		}
	}
	return nil, fmt.Errorf("item with ID %s not found", id)
}

func (d *ArrayDriver[T]) Delete(id string) error {
	for i := range d.data {
		item := d.data[i]
		itemValue := reflect.ValueOf(item)
		if itemValue.Kind() == reflect.Ptr {
			itemValue = itemValue.Elem()
		}

		idField := itemValue.FieldByName("ID")
		if idField.IsValid() {
			itemID := fmt.Sprintf("%v", idField.Interface())
			if itemID == id {
				// Remove from slice
				d.data = append(d.data[:i], d.data[i+1:]...)
				return nil
			}
		}
	}
	return fmt.Errorf("item with ID %s not found", id)
}

func (d *ArrayDriver[T]) BulkDelete(ids []string) error {
	// Delete in reverse order to avoid index issues
	for _, id := range ids {
		if err := d.Delete(id); err != nil {
			return err
		}
	}
	return nil
}

func (d *ArrayDriver[T]) GetSchema() map[string]driver.FieldDefinition {
	var zero T
	t := reflect.TypeOf(zero)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	schema := make(map[string]driver.FieldDefinition)
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)

		// Skip unexported fields
		if field.PkgPath != "" {
			continue
		}

		schema[field.Name] = driver.FieldDefinition{
			Name:       field.Name,
			Type:       field.Type.String(),
			Searchable: true,
			Sortable:   true,
			Filterable: true,
		}
	}

	return schema
}

func (d *ArrayDriver[T]) ValidateData(data map[string]interface{}) error {
	return nil
}

func (d *ArrayDriver[T]) GetName() string {
	return d.name
}

func (d *ArrayDriver[T]) GetType() driver.DriverType {
	return driver.ArrayDriver
}

func (d *ArrayDriver[T]) SupportsFiltering() bool {
	return true
}

func (d *ArrayDriver[T]) SupportsSearching() bool {
	return true
}

func (d *ArrayDriver[T]) SupportsSorting() bool {
	return true
}

// Helper methods
func (d *ArrayDriver[T]) getRawColumns(columns []column.IColumn) ([]string, bool) {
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

func (d *ArrayDriver[T]) applyFilters(data []T, filters collections.OrderedMap[string, filter.IFilters], ctx *context.ColumnContext) []T {
	if len(ctx.TableRequest.Filters) == 0 {
		return data
	}

	var filtered []T

	for _, item := range data {
		itemValue := reflect.ValueOf(item)
		if itemValue.Kind() == reflect.Ptr {
			itemValue = itemValue.Elem()
		}

		matchesAllFilters := true

		for _, filterData := range ctx.TableRequest.Filters {
			if filterData.Value == "" {
				continue
			}

			f, ok := filters.Get(filterData.Name)
			if !ok {
				continue
			}

			// Try to use array-specific filter
			if arrayFilter, ok := f.(filter.IArrayFilters[T]); ok {
				arrayFilterFn := arrayFilter.GetArrayQuery()
				if arrayFilterFn != nil {
					testData := arrayFilterFn(
						[]T{item}, filter.FilterQueryContext{
							Name:  filterData.Name,
							Value: filterData.Value,
						},
					)
					if len(testData) == 0 {
						matchesAllFilters = false
						break
					}
				}
			} else {
				// Fallback to simple field matching
				field := itemValue.FieldByName(filterData.Name)
				if field.IsValid() {
					fieldStr := fmt.Sprintf("%v", field.Interface())
					if !strings.Contains(strings.ToLower(fieldStr), strings.ToLower(filterData.Value)) {
						matchesAllFilters = false
						break
					}
				}
			}
		}

		if matchesAllFilters {
			filtered = append(filtered, item)
		}
	}

	return filtered
}

func (d *ArrayDriver[T]) applySearch(data []T, columns collections.OrderedMap[string, column.IColumn], ctx *context.ColumnContext) []T {
	if ctx.TableRequest.Search == "" {
		return data
	}

	var filtered []T

	for _, item := range data {
		matchesSearch := false

		// Search through all searchable columns
		for _, col := range columns.Values() {
			if !col.GetSearchable() {
				continue
			}

			searchContext := &context.ColumnSearchQueryContext{
				Name:  col.GetKey(),
				Value: ctx.TableRequest.Search,
			}

			// Try to use column's custom array search query
			if arraySearchFn := col.GetArraySearchQuery(); arraySearchFn != nil {
				// Convert single item to slice, call custom function
				result := arraySearchFn([]interface{}{item}, searchContext)
				if len(result) > 0 {
					matchesSearch = true
					break
				}
			} else {
				// Fallback to default reflection-based search
				itemValue := reflect.ValueOf(item)
				if itemValue.Kind() == reflect.Ptr {
					itemValue = itemValue.Elem()
				}

				field := itemValue.FieldByName(col.GetKey())
				if field.IsValid() {
					fieldStr := strings.ToLower(fmt.Sprintf("%v", field.Interface()))
					searchTerm := strings.ToLower(ctx.TableRequest.Search)
					if strings.Contains(fieldStr, searchTerm) {
						matchesSearch = true
						break
					}
				}
			}
		}

		if matchesSearch {
			filtered = append(filtered, item)
		}
	}

	return filtered
}

func (d *ArrayDriver[T]) applySorting(data []T, columns collections.OrderedMap[string, column.IColumn], ctx *context.ColumnContext) []T {
	if len(ctx.TableRequest.Sort) == 0 {
		return data
	}

	// Create a copy to avoid modifying the original
	sorted := make([]T, len(data))
	copy(sorted, data)

	// Apply sorting (only use first sort for simplicity)
	for _, sortData := range ctx.TableRequest.Sort {
		if sortData.Direction == enum.SORTNONE {
			continue
		}

		col, ok := columns.Get(sortData.Column)
		if !ok || !col.GetSortable() {
			continue
		}

		sortContext := &context.ColumnSortQueryContext{
			Name:  sortData.Column,
			Value: sortData.Direction,
		}

		// Try to use column's custom array sort query
		if arraySortFn := col.GetArraySortQuery(); arraySortFn != nil {
			// Convert to []interface{}
			interfaceData := make([]interface{}, len(sorted))
			for i, item := range sorted {
				interfaceData[i] = item
			}

			// Call custom sort function
			resultInterface := arraySortFn(interfaceData, sortContext)

			// Convert back to []T
			sorted = make([]T, len(resultInterface))
			for i, item := range resultInterface {
				if typed, ok := item.(T); ok {
					sorted[i] = typed
				}
			}
		} else {
			// Fallback to default reflection-based sorting
			sort.Slice(
				sorted, func(i, j int) bool {
					itemI := reflect.ValueOf(sorted[i])
					itemJ := reflect.ValueOf(sorted[j])

					if itemI.Kind() == reflect.Ptr {
						itemI = itemI.Elem()
					}
					if itemJ.Kind() == reflect.Ptr {
						itemJ = itemJ.Elem()
					}

					fieldI := itemI.FieldByName(sortData.Column)
					fieldJ := itemJ.FieldByName(sortData.Column)

					if !fieldI.IsValid() || !fieldJ.IsValid() {
						return false
					}

					strI := fmt.Sprintf("%v", fieldI.Interface())
					strJ := fmt.Sprintf("%v", fieldJ.Interface())

					if sortData.Direction == enum.SORTASCENDING {
						return strI < strJ
					}
					return strI > strJ
				},
			)
		}

		// Only apply first sort
		break
	}

	return sorted
}

func (d *ArrayDriver[T]) applyPagination(data []T, ctx *context.ColumnContext) []T {
	offset := ctx.TableRequest.PerPage * (ctx.TableRequest.Page - 1)
	limit := ctx.TableRequest.PerPage

	if offset >= len(data) {
		return []T{}
	}

	end := offset + limit
	if end > len(data) {
		end = len(data)
	}

	return data[offset:end]
}

func (d *ArrayDriver[T]) convertToRow(item T, rawColumns []string, idColumnExists bool) driver.ListQueryResultRow {
	itemValue := reflect.ValueOf(item)
	if itemValue.Kind() == reflect.Ptr {
		itemValue = itemValue.Elem()
	}

	var rowID string
	var rowData []string

	// Get ID
	idField := itemValue.FieldByName("ID")
	if idField.IsValid() && idField.CanInterface() {
		if id, ok := idField.Interface().(uint); ok {
			rowID = strconv.FormatUint(uint64(id), 10)
		} else if id64, ok := idField.Interface().(int64); ok {
			rowID = strconv.FormatInt(id64, 10)
		} else if idInt, ok := idField.Interface().(int); ok {
			rowID = strconv.Itoa(idInt)
		} else {
			rowID = fmt.Sprintf("%v", idField.Interface())
		}
	}

	// Get data for columns
	for _, colName := range rawColumns {
		if colName == "ID" && !idColumnExists {
			continue
		}

		fieldValue := itemValue.FieldByName(colName)
		var strValue string
		if fieldValue.IsValid() {
			strValue = fmt.Sprintf("%v", fieldValue.Interface())
		}
		rowData = append(rowData, strValue)
	}

	return driver.ListQueryResultRow{
		ID:   rowID,
		Data: rowData,
	}
}

// Register the driver
func init() {
	driver.RegisterDriver(
		"array", func(config map[string]interface{}) (interface{}, error) {
			data, ok := config["data"]
			if !ok {
				return nil, fmt.Errorf("array driver requires 'data' config parameter")
			}

			// Return factory function
			return func() interface{} {
				// This would need proper type assertion in real usage
				return &ArrayDriver[interface{}]{
					data: data.([]interface{}),
					name: "array",
				}
			}, nil
		},
	)
}
