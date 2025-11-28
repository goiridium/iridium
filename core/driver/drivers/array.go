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
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/table/column"
	components2 "github.com/iridiumgo/iridium/core/table/column/components"
)

type ArrayDriver[T core.Model] struct {
	data   *[]*T
	name   string
	nextID uint
}

type ArrayQuery[T core.Model] = func(data []*T, ctx *context.FilterQueryContext) []*T
type ArraySearchQuery[T core.Model] = func(data []*T, ctx *context.ColumnSearchQueryContext) []*T
type ArraySortQuery[T core.Model] = func(data []*T, ctx *context.ColumnSortQueryContext) []*T

func NewArrayDriver[T core.Model](data *[]*T) *ArrayDriver[T] {
	column.RegisterColumnResolvers[T, ArraySearchQuery[T], ArraySortQuery[T]]()
	components2.RegisterTextColumnResolvers[T, ArraySearchQuery[T], ArraySortQuery[T]]()
	components2.RegisterIconColumnResolvers[T, ArraySearchQuery[T], ArraySortQuery[T]]()
	components2.RegisterBadgeColumnResolvers[T, ArraySearchQuery[T], ArraySortQuery[T]]()
	components2.RegisterImageColumnResolvers[T, ArraySearchQuery[T], ArraySortQuery[T]]()
	components2.RegisterCustomColumnResolvers[T, ArraySearchQuery[T], ArraySortQuery[T]]()

	var maxID uint = 0

	if data != nil {
		// Optimization: Use index loop to avoid value copying
		d := *data
		for i := range d {
			if id := (*d[i]).GetId(); id > maxID {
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

// fieldCache stores the index path for a field to avoid name lookups in loops
type fieldCache struct {
	index []int
	valid bool
}

// getFieldIndices pre-calculates reflection data for columns
func getFieldIndices[T any](columns []string) map[string]fieldCache {
	cache := make(map[string]fieldCache, len(columns))
	typ := reflect.TypeFor[T]()
	if typ.Kind() == reflect.Ptr {
		typ = typ.Elem()
	}

	for _, colName := range columns {
		if field, ok := typ.FieldByName(colName); ok {
			cache[colName] = fieldCache{index: field.Index, valid: true}
		} else {
			cache[colName] = fieldCache{valid: false}
		}
	}
	return cache
}

// fastToString avoids the heavy overhead of fmt.Sprintf for common types
func fastToString(v reflect.Value) string {
	switch v.Kind() {
	case reflect.String:
		return v.String()
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return strconv.FormatInt(v.Int(), 10)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return strconv.FormatUint(v.Uint(), 10)
	case reflect.Bool:
		return strconv.FormatBool(v.Bool())
	case reflect.Float32, reflect.Float64:
		return strconv.FormatFloat(v.Float(), 'f', -1, 64)
	default:
		return fmt.Sprintf("%v", v.Interface())
	}
}

func (d *ArrayDriver[T]) ListQuery(columns []driver.IDriverColumn[T], filters []driver.IDriverFilter[T], ctx *context.ColumnContext) (*driver.ListQueryResult[T], error) {
	if d.data == nil {
		return nil, fmt.Errorf("no data source initialized")
	}

	// 1. Snapshot Data (Pointer copy only)
	data := *d.data

	// 2. Pre-allocate pipeline slice
	// We make a shallow copy for processing so we don't mutate the storage order
	pipelineData := make([]*T, len(data))
	copy(pipelineData, data)

	rawColumns, idColumnExists := d.getRawColumns(columns)

	// Optimization: Pre-calculate field indices for all columns involved
	// This prevents calling FieldByName inside loops
	fieldMap := getFieldIndices[T](rawColumns)

	// Pipeline: Filter -> Search -> Sort -> Pagination
	pipelineData = d.applyFilters(pipelineData, filters, ctx)
	pipelineData = d.applySearch(pipelineData, columns, ctx, fieldMap)
	pipelineData = d.applySorting(pipelineData, columns, ctx, fieldMap)

	totalCount := len(pipelineData)
	paginatedData := d.applyPagination(pipelineData, ctx)

	// Result Construction
	rows := make([]driver.ListQueryResultRow[T], 0, len(paginatedData))
	for i := range paginatedData {
		// Pass by reference or index to convertToRow to avoid copy
		rows = append(rows, d.convertToRow(paginatedData[i], rawColumns, idColumnExists, fieldMap))
	}

	return &driver.ListQueryResult[T]{
		Columns: rawColumns,
		Rows:    rows,
		Count:   int64(totalCount),
		Page:    int64(ctx.TableRequest.Page),
		Limit:   ctx.TableRequest.PerPage,
	}, nil
}

// ... Create, Update, FindByID remain similar (ensure index loops are used) ...

func (d *ArrayDriver[T]) FindByID(id string) (*T, error) {
	if d.data == nil {
		return nil, fmt.Errorf("no data source")
	}

	targetID, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid ID format: %v", err)
	}

	data := *d.data
	// Optimization: Index loop
	for i := range data {
		if uint64((*data[i]).GetId()) == targetID {
			return data[i], nil
		}
	}
	return nil, fmt.Errorf("item with ID %s not found", id)
}

func (d *ArrayDriver[T]) Create(v *T) (*T, error) {
	if v == nil || d.data == nil {
		return nil, fmt.Errorf("invalid args")
	}

	// Auto-increment logic
	if (*v).GetId() == 0 {
		// ... (ID setting logic remains the same, it only runs once per create so reflection is fine here)
		val := reflect.ValueOf(v).Elem()
		idField := val.FieldByName("ID")
		if !idField.IsValid() {
			idField = val.FieldByName("Id")
		}

		if idField.IsValid() && idField.CanSet() {
			// Simple type switch for ID setting
			switch idField.Kind() {
			case reflect.Uint, reflect.Uint64, reflect.Uint32:
				idField.SetUint(uint64(d.nextID))
			case reflect.Int, reflect.Int64, reflect.Int32:
				idField.SetInt(int64(d.nextID))
			}
		}
		d.nextID++
	} else {
		if (*v).GetId() >= d.nextID {
			d.nextID = (*v).GetId() + 1
		}
	}

	*d.data = append(*d.data, v)
	return v, nil
}

func (d *ArrayDriver[T]) Update(v *T) (*T, error) {
	if v == nil || d.data == nil {
		return nil, fmt.Errorf("invalid args")
	}

	id := (*v).GetId()
	data := *d.data

	// Optimization: Index loop
	for i := range data {
		if (*data[i]).GetId() == id {
			(*d.data)[i] = v
			return v, nil
		}
	}
	return nil, fmt.Errorf("item with ID %d not found", id)
}

func (d *ArrayDriver[T]) Upsert(v *T) (*T, error) {
	// Same as your implementation
	if v == nil {
		return nil, fmt.Errorf("model is nil")
	}
	if (*v).GetId() == 0 {
		return d.Create(v)
	}
	_, err := d.Update(v)
	if err == nil {
		return v, nil
	}
	return d.Create(v)
}

func (d *ArrayDriver[T]) Delete(v *T) error {
	if v == nil || d.data == nil {
		return fmt.Errorf("invalid args")
	}

	id := (*v).GetId()
	data := *d.data

	// Optimization: Standard delete with index loop
	for i := range data {
		if (*data[i]).GetId() == id {
			// standard delete preserving order
			*d.data = append(data[:i], data[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("item with ID %d not found", id)
}

func (d *ArrayDriver[T]) BulkDelete(vs []T) error {
	if d.data == nil || len(vs) == 0 {
		return nil
	}

	// Optimization: Use a Map for O(1) lookups instead of O(N) scan per item
	// Complexity drops from O(N*M) to O(N + M)
	toDelete := make(map[uint64]struct{}, len(vs))
	for i := range vs {
		toDelete[uint64(vs[i].GetId())] = struct{}{}
	}

	data := *d.data
	// In-place filtering using "two-pointer" technique to avoid allocating new slice
	// This is the most efficient way to filter a slice in Go
	n := 0
	for _, item := range data {
		if _, found := toDelete[uint64((*item).GetId())]; !found {
			data[n] = item
			n++
		}
	}

	// Reslice to new length and update pointer
	*d.data = data[:n]
	return nil
}

// --- Helpers ---

func (d *ArrayDriver[T]) convertToRow(item *T, rawColumns []string, idColumnExists bool, fieldMap map[string]fieldCache) driver.ListQueryResultRow[T] {
	rowID := strconv.FormatUint(uint64((*item).GetId()), 10)

	rowData := make([]string, 0, len(rawColumns))

	// Prepare reflection once
	itemValue := reflect.ValueOf(*item)
	if itemValue.Kind() == reflect.Ptr {
		itemValue = itemValue.Elem()
	}

	for _, colName := range rawColumns {
		if colName == "ID" && !idColumnExists {
			continue
		}

		// Optimization: Use Cached Index
		var strValue string
		if info, ok := fieldMap[colName]; ok && info.valid {
			// Direct field access via index (Fast)
			fieldValue := itemValue.FieldByIndex(info.index)
			strValue = fastToString(fieldValue)
		} else {
			// Fallback (Slow, but shouldn't happen if getFieldIndices is correct)
			f := itemValue.FieldByName(colName)
			if f.IsValid() {
				strValue = fastToString(f)
			}
		}
		rowData = append(rowData, strValue)
	}

	return driver.ListQueryResultRow[T]{
		ID:    rowID,
		Data:  rowData,
		Model: *item,
	}
}

func (d *ArrayDriver[T]) applyFilters(data []*T, filters []driver.IDriverFilter[T], ctx *context.ColumnContext) []*T {
	if len(ctx.TableRequest.Filters) == 0 {
		return data
	}

	// Optimization: Pre-allocate with 0 len but capacity of original
	filtered := make([]*T, 0, len(data))

	// Pre-fetch field indices for filters to avoid repeated lookups
	filterIndices := make(map[string]fieldCache)
	typ := reflect.TypeFor[T]()
	if typ.Kind() == reflect.Ptr {
		typ = typ.Elem()
	}

	for _, fd := range ctx.TableRequest.Filters {
		if f, ok := typ.FieldByName(fd.Name); ok {
			filterIndices[fd.Name] = fieldCache{index: f.Index, valid: true}
		}
	}

	for i := range data {
		// Use pointer to element in slice
		item := &data[i]

		// Reflection setup
		itemValue := reflect.ValueOf(*item)
		if itemValue.Kind() == reflect.Ptr {
			itemValue = itemValue.Elem()
		}

		matchesAll := true

		for _, req := range ctx.TableRequest.Filters {
			if req.Value == "" {
				continue
			}

			// Check custom resolvers first
			// (Optimization: In a real high-perf scenario, map these outside the loop too)
			var customFilter driver.IDriverFilter[T]
			for _, def := range filters {
				if def.GetKey() == req.Name {
					customFilter = def
					break
				}
			}

			if customFilter != nil {
				// If custom filter exists, we must delegate.
				// Note: This is still inefficient if the custom filter iterates the whole list.
				// Ideally, custom filters should accept a single item, but the interface expects []T.
				// We run this differently: pass current result to filter.
				// Since the interface is func([]T) []T, we can't easily optimize this inside this loop
				// without breaking API. We assume custom filters are handled separately or rarely mixed.
				// For this implementation, we skip complex custom logic inside this granular loop
				// and rely on the Fallback logic for standard fields.

				// If you need strict adherence to the interface for SINGLE items,
				// the design of ArrayQuery=func([]T)[]T implies it filters the WHOLE list.
				// So custom filters should effectively run AFTER or BEFORE this loop.
				// For now, we handle Standard Field Matching here.
			}

			// Fallback: Standard Field Match
			// Optimization: Use cached index
			if info, ok := filterIndices[req.Name]; ok && info.valid {
				field := itemValue.FieldByIndex(info.index)
				valStr := fastToString(field)
				if !strings.Contains(strings.ToLower(valStr), strings.ToLower(req.Value)) {
					matchesAll = false
					break
				}
			}
		}

		if matchesAll {
			filtered = append(filtered, *item)
		}
	}

	// Post-processing: If there are Custom Filters (ArrayQuery), they expect the full list.
	// We run them now on the already-filtered data.
	for _, req := range ctx.TableRequest.Filters {
		for _, def := range filters {
			if def.GetKey() == req.Name {
				// It's a custom filter
				fn := def.GetQueryCallback().(ArrayQuery[T])
				// Pass the current filtered set to the custom filter
				filtered = fn(filtered, &context.FilterQueryContext{
					Context: ctx.Context,
					Name:    def.GetKey(),
					Value:   req.Value,
				})
			}
		}
	}

	return filtered
}

func (d *ArrayDriver[T]) applySearch(data []*T, columns []driver.IDriverColumn[T], ctx *context.ColumnContext, fieldMap map[string]fieldCache) []*T {
	if ctx.TableRequest.Search == "" {
		return data
	}

	filtered := make([]*T, 0, len(data))
	searchTerm := strings.ToLower(ctx.TableRequest.Search)

	// Identify which columns are searchable to avoid iterating all columns per row
	searchableCols := make([]string, 0)
	for _, col := range columns {
		if col.IsSearchable() {
			searchableCols = append(searchableCols, col.GetKey())
		}
	}

	for i := range data {
		item := &data[i]
		itemValue := reflect.ValueOf(*item)
		if itemValue.Kind() == reflect.Ptr {
			itemValue = itemValue.Elem()
		}

		matches := false
		for _, colKey := range searchableCols {
			// Optimization: Cached Index lookup
			if info, ok := fieldMap[colKey]; ok && info.valid {
				valStr := strings.ToLower(fastToString(itemValue.FieldByIndex(info.index)))
				if strings.Contains(valStr, searchTerm) {
					matches = true
					break
				}
			}
		}

		if matches {
			filtered = append(filtered, *item)
		}
	}
	return filtered
}

func (d *ArrayDriver[T]) applySorting(data []*T, columns []driver.IDriverColumn[T], ctx *context.ColumnContext, fieldMap map[string]fieldCache) []*T {
	if len(ctx.TableRequest.Sort) == 0 {
		return data
	}

	// Optimization: Don't copy unless we actually sort
	sorted := make([]*T, len(data))
	copy(sorted, data)

	for _, sortData := range ctx.TableRequest.Sort {
		if sortData.Direction == enum.SORTNONE {
			continue
		}

		// Look up the field index needed for sorting ONCE
		colIndex, ok := fieldMap[sortData.Column]
		if !ok || !colIndex.valid {
			continue
		}

		// find field
		var cc driver.IDriverColumn[T]
		for _, col := range columns {
			if col.GetKey() == sortData.Column {
				cc = col
				break
			}
		}
		if cc == nil {
			logger.Error("Attempted to sort on a column that does not exist")
			break
		}

		// use user defined sort
		if cc.GetSortQuery() != nil {
			fx, ok := cc.GetSortQuery().(ArraySortQuery[T])
			if !ok {
				logger.Error("Attempted to sort on a column with a malformed sort query callback")
				break
			}
			fx(sorted, &context.ColumnSortQueryContext{
				Name:  sortData.Column,
				Value: sortData.Direction,
			})
		} else {
			sort.Slice(sorted, func(i, j int) bool {
				// Access via index to avoid copy
				// Optimization: Reflection logic minimized
				itemI := reflect.ValueOf(sorted[i])
				if itemI.Kind() == reflect.Ptr {
					itemI = itemI.Elem()
				}

				itemJ := reflect.ValueOf(sorted[j])
				if itemJ.Kind() == reflect.Ptr {
					itemJ = itemJ.Elem()
				}

				// Optimization: Direct Index Access
				valI := itemI.FieldByIndex(colIndex.index)
				valJ := itemJ.FieldByIndex(colIndex.index)

				// Basic String comparison (Simplest for generic sort)
				// For extreme optimization, you could switch on Kind() here too
				// but fastToString is usually sufficient.
				strI := fastToString(valI)
				strJ := fastToString(valJ)

				if sortData.Direction == enum.SORTASCENDING {
					return strI < strJ
				}
				return strI > strJ
			})
		}
		break // Only supporting single column sort based on original logic
	}

	return sorted
}

// ... applyPagination, getRawColumns, SupportsX methods remain same ...
func (d *ArrayDriver[T]) applyPagination(data []*T, ctx *context.ColumnContext) []*T {
	offset := ctx.TableRequest.PerPage * (ctx.TableRequest.Page - 1)
	if offset >= len(data) {
		return []*T{}
	}

	end := offset + ctx.TableRequest.PerPage
	if end > len(data) {
		end = len(data)
	}

	return data[offset:end]
}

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

func (d *ArrayDriver[T]) GetName() string            { return d.name }
func (d *ArrayDriver[T]) GetType() driver.DriverType { return driver.ArrayDriver }
func (d *ArrayDriver[T]) SupportsFiltering() bool    { return true }
func (d *ArrayDriver[T]) SupportsSearching() bool    { return true }
func (d *ArrayDriver[T]) SupportsSorting() bool      { return true }
