package drivers

import (
	"fmt"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/table"
	"github.com/iridiumgo/iridium/core/table/column"
	"github.com/iridiumgo/iridium/core/table/filter"
	"github.com/iridiumgo/iridium/core/util"
	"reflect"
)

type ArrayDriver[T any] struct {
	data []T
	name string
}

func NewArrayDriver[T any](data []T) *ArrayDriver[T] {
	return &ArrayDriver[T]{
		data: data,
		name: "array",
	}
}

func (d *ArrayDriver[T]) ListQuery(columns collections.OrderedMap[string, column.IColumn], filters collections.OrderedMap[string, filter.IFilters], ctx *context.ColumnContext) (*driver.ListQueryResult, error) {
	// Your array processing logic here
	// Filter, sort, paginate the data slice
	// filteredData := d.applyFilters(d.data, resolvableTable, ctx)
	// sortedData := d.applySorting(filteredData, resolvableTable, ctx)
	sortedData := d.data
	totalCount := len(sortedData)
	paginatedData := d.applyPagination(sortedData, ctx)

	result := &driver.ListQueryResult{
		Count: int64(totalCount),
		Page:  int64(ctx.TableRequest.Page),
		Limit: ctx.TableRequest.PerPage,
	}

	// Convert to result format
	for _, item := range paginatedData {
		row := d.convertToRow(item)
		result.Rows = append(result.Rows, row)
	}

	return result, nil
}

func (d *ArrayDriver[T]) FindByID(id string) (*T, error) {
	for _, item := range d.data {
		itemValue := reflect.ValueOf(item)
		if itemValue.Kind() == reflect.Ptr {
			itemValue = itemValue.Elem()
		}

		idField := itemValue.FieldByName("ID")
		if idField.IsValid() {
			itemID := fmt.Sprintf("%v", idField.Interface())
			if itemID == id {
				return &item, nil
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
	var value map[string][]string
	value, err = util.StructToURLValues(model)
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
			field.Set(reflect.ValueOf(value))
		}
	}

	// Generate ID if not provided
	if _, hasID := data["ID"]; !hasID {
		idField := resultValue.FieldByName("ID")
		if idField.IsValid() && idField.CanSet() {
			newID := len(d.data) + 1
			idField.Set(reflect.ValueOf(uint(newID)))
		}
	}

	// Add to array
	d.data = append(d.data, result)

	return &result, nil
}

func (d *ArrayDriver[T]) Update(id string, data map[string]interface{}) (*T, error) {
	for i, item := range d.data {
		itemValue := reflect.ValueOf(item)
		if itemValue.Kind() == reflect.Ptr {
			itemValue = itemValue.Elem()
		}

		idField := itemValue.FieldByName("ID")
		if idField.IsValid() {
			itemID := fmt.Sprintf("%v", idField.Interface())
			if itemID == id {
				// Update the item
				itemPtr := &d.data[i]
				itemValue := reflect.ValueOf(itemPtr).Elem()

				for key, value := range data {
					field := itemValue.FieldByName(key)
					if field.IsValid() && field.CanSet() {
						field.Set(reflect.ValueOf(value))
					}
				}

				return itemPtr, nil
			}
		}
	}
	return nil, fmt.Errorf("item with ID %s not found", id)
}

func (d *ArrayDriver[T]) Delete(id string) error {
	for i, item := range d.data {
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
	for _, id := range ids {
		if err := d.Delete(id); err != nil {
			return err
		}
	}
	return nil
}

func (d *ArrayDriver[T]) GetSchema() map[string]driver.FieldDefinition {
	// Similar to GormDriver
	var zero T
	t := reflect.TypeOf(zero)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	schema := make(map[string]driver.FieldDefinition)
	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		schema[field.Name] = driver.FieldDefinition{
			Name:       field.Name,
			Type:       field.Type.String(),
			Searchable: true,
			Sortable:   true,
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

// Helper methods
func (d *ArrayDriver[T]) applyFilters(data []T, table table.TableResolvable[T], ctx *context.ColumnContext) []T {
	// Implement filtering logic
	return data
}

func (d *ArrayDriver[T]) applySorting(data []T, table table.TableResolvable[T], ctx *context.ColumnContext) []T {
	for i, j := 0, len(data)-1; i < j; i, j = i+1, j-1 {
		data[i], data[j] = data[j], data[i]
	}
	return data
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

func (d *ArrayDriver[T]) convertToRow(item T) driver.ListQueryResultRow {
	// Convert item to row format
	// Implementation similar to your existing code
	data, err := util.StructToSlice(item)
	if err != nil {
		return driver.ListQueryResultRow{}
	}
	var values []string
	for _, val := range data {
		values = append(values, val)
	}
	return driver.ListQueryResultRow{
		ID:   "1",
		Data: values,
	}
}

// Handle the driver
func init() {
	driver.RegisterDriver(
		"array", func(config map[string]interface{}) (interface{}, error) {
			// Return factory function
			return func(data interface{}) interface{} {
				// This would need proper type assertion in real usage
				return NewArrayDriver(data.([]interface{}))
			}, nil
		},
	)
}
