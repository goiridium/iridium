package drivers

import (
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"strings"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/table/column"
	components2 "github.com/iridiumgo/iridium/core/table/column/components"
)

type ArrayDriver[T core.Model] struct {
	data   *[]T
	name   string
	nextID uint
}

type ArrayQuery[T core.Model] = func(data []T, ctx *context.FilterQueryContext) []T
type ArraySearchQuery[T core.Model] = func(data []T, ctx *context.ColumnSearchQueryContext) []T
type ArraySortQuery[T core.Model] = func(data []T, ctx *context.ColumnSortQueryContext) []T

func NewArrayDriver[T core.Model](data *[]T) *ArrayDriver[T] {
	column.RegisterColumnResolvers[T, ArraySearchQuery[T], ArraySortQuery[T]]()
	components2.RegisterTextColumnResolvers[T, ArraySearchQuery[T], ArraySortQuery[T]]()
	components2.RegisterIconColumnResolvers[T, ArraySearchQuery[T], ArraySortQuery[T]]()
	components2.RegisterBadgeColumnResolvers[T, ArraySearchQuery[T], ArraySortQuery[T]]()
	components2.RegisterImageColumnResolvers[T, ArraySearchQuery[T], ArraySortQuery[T]]()
	components2.RegisterCustomColumnResolvers[T, ArraySearchQuery[T], ArraySortQuery[T]]()

	var maxID uint = 0

	if data != nil {
		// Dereference to iterate existing data
		for _, item := range *data {
			if id := item.GetId(); id > maxID {
				maxID = id
			}
		}
	}

	return &ArrayDriver[T]{
		data:   data,
		name:   "array",
		nextID: maxID + 1,
	}
}

func (d *ArrayDriver[T]) GetModelId(model *T) (string, error) {
	if model == nil {
		return "", fmt.Errorf("model is nil")
	}
	val := *model
	return strconv.FormatUint(uint64(val.GetId()), 10), nil
}

func (d *ArrayDriver[T]) ListQuery(columns []driver.IDriverColumn[T], filters []driver.IDriverFilter[T], ctx *context.ColumnContext) (*driver.ListQueryResult[T], error) {
	if d.data == nil {
		return nil, fmt.Errorf("no data source initialized")
	}

	// Create a local copy of the slice header for reading/sorting/filtering
	// This does not copy the underlying array elements, just the reference
	data := *d.data

	rawColumns, idColumnExists := d.getRawColumns(columns)

	// Make a shallow copy for filtering so we don't resort the actual persistent array
	filteredData := make([]T, len(data))
	copy(filteredData, data)

	// Apply filters
	filteredData = d.applyFilters(filteredData, filters, ctx)

	// Apply search
	filteredData = d.applySearch(filteredData, columns, ctx)

	// Apply sorting
	filteredData = d.applySorting(filteredData, columns, ctx)

	totalCount := len(filteredData)

	// Apply pagination
	paginatedData := d.applyPagination(filteredData, ctx)

	result := &driver.ListQueryResult[T]{
		Columns: rawColumns,
		Rows:    make([]driver.ListQueryResultRow[T], 0),
		Count:   int64(totalCount),
		Page:    int64(ctx.TableRequest.Page),
		Limit:   ctx.TableRequest.PerPage,
	}

	for _, item := range paginatedData {
		row := d.convertToRow(item, rawColumns, idColumnExists)
		result.Rows = append(result.Rows, row)
	}

	return result, nil
}

func (d *ArrayDriver[T]) FindByID(id string) (*T, error) {
	if d.data == nil {
		return nil, fmt.Errorf("no data source")
	}

	targetID, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid ID format: %v", err)
	}

	// Iterate over the dereferenced slice
	for i := range *d.data {
		// Use index access to ensure we get a pointer to the actual element if needed,
		// though here we just return a pointer to the copy in the slice
		if uint64((*d.data)[i].GetId()) == targetID {
			return &(*d.data)[i], nil
		}
	}
	return nil, fmt.Errorf("item with ID %s not found", id)
}

func (d *ArrayDriver[T]) Create(v *T) (*T, error) {
	if v == nil {
		return nil, fmt.Errorf("cannot create nil model")
	}
	if d.data == nil {
		return nil, fmt.Errorf("data source is nil")
	}

	// Logic: If ID is 0, auto-increment. If ID is provided, keep it (and update nextID if needed).
	if (*v).GetId() == 0 {
		val := reflect.ValueOf(v).Elem()

		// Try "ID" then "Id"
		idField := val.FieldByName("ID")
		if !idField.IsValid() {
			idField = val.FieldByName("Id")
		}

		if idField.IsValid() && idField.CanSet() {
			switch idField.Kind() {
			case reflect.Uint, reflect.Uint64, reflect.Uint32:
				idField.SetUint(uint64(d.nextID))
			case reflect.Int, reflect.Int64, reflect.Int32:
				idField.SetInt(int64(d.nextID))
			}
		}
		d.nextID++
	} else {
		// If the user provided an ID, ensure our auto-incrementer skips past it
		if (*v).GetId() >= d.nextID {
			d.nextID = (*v).GetId() + 1
		}
	}

	// IMPORTANT: Update the underlying slice through the pointer
	*d.data = append(*d.data, *v)
	return v, nil
}

func (d *ArrayDriver[T]) Update(v *T) (*T, error) {
	if v == nil {
		return nil, fmt.Errorf("cannot update nil model")
	}
	if d.data == nil {
		return nil, fmt.Errorf("data source is nil")
	}

	val := *v
	id := val.GetId()

	for i := range *d.data {
		if (*d.data)[i].GetId() == id {
			// Update the actual element in the underlying array
			(*d.data)[i] = *v
			return v, nil
		}
	}
	return nil, fmt.Errorf("item with ID %d not found", id)
}

func (d *ArrayDriver[T]) Upsert(v *T) (*T, error) {
	if v == nil {
		return nil, fmt.Errorf("model is nil")
	}

	val := *v
	if val.GetId() == 0 {
		return d.Create(v)
	}

	// Try to update
	_, err := d.Update(v)
	if err == nil {
		return v, nil
	}

	// Update failed (ID not found), so we append (Create)
	// Create logic handles manual IDs now, so this is safe
	return d.Create(v)
}

func (d *ArrayDriver[T]) Delete(v *T) error {
	if v == nil {
		return fmt.Errorf("model is nil")
	}
	if d.data == nil {
		return fmt.Errorf("data source is nil")
	}

	val := *v
	id := val.GetId()

	for i, item := range *d.data {
		if item.GetId() == id {
			// IMPORTANT: Modify the slice header pointed to by d.data
			*d.data = append((*d.data)[:i], (*d.data)[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("item with ID %d not found", id)
}

func (d *ArrayDriver[T]) BulkDelete(vs []T) error {
	// Note: Repeated calls to Delete is slightly inefficient (O(N^2)) but safe.
	// For small array drivers, this is acceptable.
	for _, v := range vs {
		_ = d.Delete(&v)
	}
	return nil
}

// ... Helpers (getRawColumns, convertToRow, applyFilters, applySearch, applySorting, applyPagination)
// ... match your previous implementations, but operate on local slice copies passed into them.
// ... (Include the implementations from the previous step here, they work fine with []T)

// Example implementation of one helper to ensure context:
func (d *ArrayDriver[T]) getRawColumns(columns []driver.IDriverColumn[T]) ([]string, bool) {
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

func (d *ArrayDriver[T]) convertToRow(item T, rawColumns []string, idColumnExists bool) driver.ListQueryResultRow[T] {
	// Get ID via Interface
	rowID := strconv.FormatUint(uint64(item.GetId()), 10)

	var rowData []string
	itemValue := reflect.ValueOf(item)
	if itemValue.Kind() == reflect.Ptr {
		itemValue = itemValue.Elem()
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

	return driver.ListQueryResultRow[T]{
		ID:    rowID,
		Data:  rowData,
		Model: item,
	}
}

func (d *ArrayDriver[T]) applyFilters(data []T, filters []driver.IDriverFilter[T], ctx *context.ColumnContext) []T {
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

			// Find corresponding filter definition
			found := false
			var filterValue string
			var f driver.IDriverFilter[T]
			for _, def := range filters {
				if def.GetKey() == filterData.Name {
					f = def
					filterValue = filterData.Value
					found = true
					break
				}
			}

			if !found {
				// Fallback: Simple string match on field
				field := itemValue.FieldByName(filterData.Name)
				if field.IsValid() {
					fieldStr := fmt.Sprintf("%v", field.Interface())
					if !strings.Contains(strings.ToLower(fieldStr), strings.ToLower(filterData.Value)) {
						matchesAllFilters = false
						break
					}
				}
				continue
			}

			fx := f.GetQueryCallback().(ArrayQuery[T])
			filtered = fx(data, &context.FilterQueryContext{
				Context: ctx.Context,
				Name:    f.GetKey(),
				Value:   filterValue,
			})
		}

		if matchesAllFilters {
			filtered = append(filtered, item)
		}
	}
	return filtered
}

func (d *ArrayDriver[T]) applySearch(data []T, columns []driver.IDriverColumn[T], ctx *context.ColumnContext) []T {
	if ctx.TableRequest.Search == "" {
		return data
	}

	var filtered []T
	searchTerm := strings.ToLower(ctx.TableRequest.Search)

	for _, item := range data {
		matchesSearch := false
		itemValue := reflect.ValueOf(item)
		if itemValue.Kind() == reflect.Ptr {
			itemValue = itemValue.Elem()
		}

		for _, col := range columns {
			if !col.IsSearchable() {
				continue
			}

			field := itemValue.FieldByName(col.GetKey())
			if field.IsValid() {
				fieldStr := strings.ToLower(fmt.Sprintf("%v", field.Interface()))
				if strings.Contains(fieldStr, searchTerm) {
					matchesSearch = true
					break
				}
			}
		}

		if matchesSearch {
			filtered = append(filtered, item)
		}
	}
	return filtered
}

func (d *ArrayDriver[T]) applySorting(data []T, columns []driver.IDriverColumn[T], ctx *context.ColumnContext) []T {
	if len(ctx.TableRequest.Sort) == 0 {
		return data
	}

	sorted := make([]T, len(data))
	copy(sorted, data)

	for _, sortData := range ctx.TableRequest.Sort {
		if sortData.Direction == enum.SORTNONE {
			continue
		}

		sort.Slice(sorted, func(i, j int) bool {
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
		})
		break // Only apply first sort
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

// Required interface methods stubbed
func (d *ArrayDriver[T]) GetSchema() map[string]driver.FieldDefinition   { return nil }
func (d *ArrayDriver[T]) ValidateData(data map[string]interface{}) error { return nil }
func (d *ArrayDriver[T]) GetName() string                                { return d.name }
func (d *ArrayDriver[T]) GetType() driver.DriverType                     { return driver.ArrayDriver }
func (d *ArrayDriver[T]) SupportsFiltering() bool                        { return true }
func (d *ArrayDriver[T]) SupportsSearching() bool                        { return true }
func (d *ArrayDriver[T]) SupportsSorting() bool                          { return true }
