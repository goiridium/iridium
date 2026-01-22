package arraydriver

import (
	"fmt"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"sync"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/context/ctxTable"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/enum"
)

type ArrayDriver[T core.Model] struct {
	data          *[]T
	mu            sync.RWMutex
	name          string
	nextID        uint
	globalQueryFn ArrayGlobalQuery[T]
}

type ArrayGlobalQuery[T core.Model] = func(db []T) []T
type ArrayFilterQuery[T core.Model] = func(data *T, ctx *ctxTable.FilterQuery) bool
type ArraySearchQuery[T core.Model] = func(data *T, ctx *ctxDriver.ColumnSearchQueryContext) bool
type ArraySortQuery[T core.Model] = func(a, b *T, ctx *ctxDriver.ColumnSortQueryContext) bool

func NewArrayDriver[T core.Model](data *[]T) *ArrayDriver[T] {
	batch.RegisterTypesForDriver[T, ArraySearchQuery[T], ArraySortQuery[T], ArrayFilterQuery[T]]()
	var maxID uint = 0

	if data != nil {
		// Optimization: Use index loop to avoid value copying
		d := *data
		for i := range d {
			if id := core.GetID[T](&d[i]); id > maxID {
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

func (ad *ArrayDriver[T]) GlobalQuery(fn ArrayGlobalQuery[T]) *ArrayDriver[T] {
	ad.globalQueryFn = fn
	return ad
}

// fieldCache stores the index path for a field to avoid name lookups in loops
type fieldCache struct {
	index []int
	valid bool
}

// getFieldIndices pre-calculates reflection data for columns
func getFieldIndices[T any](columns []string) map[string]fieldCache {
	cache := make(map[string]fieldCache, len(columns))
	baseType := reflect.TypeFor[T]()
	if baseType.Kind() == reflect.Ptr {
		baseType = baseType.Elem()
	}

	for _, colName := range columns {
		parts := strings.Split(colName, ".")
		var finalIndex []int
		currentType := baseType
		isValid := true

		for _, part := range parts {
			// Handle pointers in the chain
			if currentType.Kind() == reflect.Ptr {
				currentType = currentType.Elem()
			}

			if currentType.Kind() != reflect.Struct {
				isValid = false
				break
			}

			field, ok := currentType.FieldByName(part)
			if !ok {
				isValid = false
				break
			}

			// Append the index for this level
			finalIndex = append(finalIndex, field.Index...)
			currentType = field.Type
		}

		if isValid {
			cache[colName] = fieldCache{index: finalIndex, valid: true}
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

func (d *ArrayDriver[T]) ListQuery(columns []driver.IDriverColumn[T], filters []driver.IDriverFilter[T], ctx *ctxDriver.Column) (*driver.ListQueryResult[T], error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	if d.data == nil {
		return nil, fmt.Errorf("no data source initialized")
	}

	// 1. Snapshot Data (Pointer copy only)
	data := *d.data
	if d.globalQueryFn != nil {
		data = d.globalQueryFn(data)
	}
	totalLen := len(data)

	// 2. Pre-allocate pipeline slice
	resultIndices := make([]int, totalLen)
	for i := 0; i < totalLen; i++ {
		resultIndices[i] = i
	}

	rawColumns, idColumnExists := d.getRawColumns(columns)

	// Optimization: Pre-calculate field indices for all columns involved
	fieldMap := getFieldIndices[T](rawColumns)

	// Pipeline: Filter -> Search -> Sort -> Pagination
	resultIndices = d.applyFilters(data, resultIndices, filters, ctx, fieldMap)
	resultIndices = d.applySearch(data, resultIndices, columns, ctx, fieldMap)
	d.applySorting(data, resultIndices, columns, ctx, fieldMap)

	totalCount := int64(len(resultIndices))
	resultIndices = d.applyPagination(resultIndices, ctx)

	// Result Construction
	rows := make([]driver.ListQueryResultRow[T], 0, len(resultIndices))
	for _, idx := range resultIndices {
		// Pass by reference or index to convertToRow to avoid copy
		rows = append(rows, d.convertToRow(&data[idx], rawColumns, idColumnExists, fieldMap))
	}

	return &driver.ListQueryResult[T]{
		Columns: rawColumns,
		Rows:    rows,
		Count:   totalCount,
		Page:    int64(ctx.TableRequest.Page),
		Limit:   ctx.TableRequest.PerPage,
	}, nil
}

func (d *ArrayDriver[T]) FindByID(id string, _ ...string) (*T, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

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
		if uint64(core.GetID[T](&data[i])) == targetID {
			return &data[i], nil
		}
	}
	return nil, fmt.Errorf("item with ID %s not found", id)
}

func (d *ArrayDriver[T]) Create(v *T) (*T, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if v == nil || d.data == nil {
		return nil, fmt.Errorf("invalid args")
	}

	// Auto-increment logic
	currentID := core.GetID[T](v)

	if currentID == 0 {
		newID := d.nextID
		d.nextID++
		if err := core.SetID[T](v, newID); err != nil {
			return nil, err
		}
	} else {
		if currentID >= d.nextID {
			d.nextID = currentID + 1
		}
	}

	*d.data = append(*d.data, *v)
	return v, nil
}

func (d *ArrayDriver[T]) Update(v *T) (*T, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if v == nil || d.data == nil {
		return nil, fmt.Errorf("invalid args")
	}

	id := core.GetID[T](v)
	if id == 0 {
		return nil, fmt.Errorf("item does not have an ID field")
	}
	data := *d.data

	// Optimization: Index loop
	for i := range data {
		if core.GetID[T](&data[i]) == id {
			(*d.data)[i] = *v
			return v, nil
		}
	}
	return nil, fmt.Errorf("item with ID %d not found", id)
}

func (d *ArrayDriver[T]) Upsert(v *T) (*T, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if v == nil {
		return nil, fmt.Errorf("model is nil")
	}

	id := core.GetID[T](v)

	if id == 0 {
		newID := d.nextID
		d.nextID++
		if err := core.SetID[T](v, newID); err != nil {
			return nil, err
		}
		*d.data = append(*d.data, *v)
		return v, nil
	}

	data := *d.data
	for i := range data {
		if core.GetID[T](&data[i]) == id {
			(*d.data)[i] = *v
			return v, nil
		}
	}

	*d.data = append(*d.data, *v)
	if id >= d.nextID {
		d.nextID = id + 1
	}
	return v, nil
}

func (d *ArrayDriver[T]) Delete(v *T) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if v == nil || d.data == nil {
		return fmt.Errorf("invalid args")
	}

	id := core.GetID[T](v)
	data := *d.data

	// Optimization: Standard delete with index loop
	for i := range data {
		if core.GetID[T](&data[i]) == id {
			// standard delete preserving order
			*d.data = append(data[:i], data[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("item with ID %d not found", id)
}

func (d *ArrayDriver[T]) BulkDelete(vs []T) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.data == nil || len(vs) == 0 {
		return nil
	}

	// Optimization: Use a Map for O(1) lookups instead of O(N) scan per item
	// Complexity drops from O(N*M) to O(N + M)
	toDelete := make(map[uint64]struct{}, len(vs))
	for i := range vs {
		toDelete[uint64(core.GetID[T](&vs[i]))] = struct{}{}
	}

	data := *d.data
	// In-place filtering using "two-pointer" technique to avoid allocating new slice
	// This is the most efficient way to filter a slice in Go
	n := 0
	for _, item := range data {
		if _, found := toDelete[uint64(core.GetID[T](&item))]; !found {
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
	rowID := strconv.FormatUint(uint64(core.GetID[T](item)), 10)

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

func (d *ArrayDriver[T]) applyFilters(data []T, indices []int, filters []driver.IDriverFilter[T], ctx *ctxDriver.Column, fieldMap map[string]fieldCache) []int {
	if len(ctx.TableRequest.Filters) == 0 {
		return indices
	}

	// Optimization: Pre-allocate with 0 len but capacity of original
	n := 0
	for _, idx := range indices {
		// Use pointer to element in slice
		item := &data[idx]

		matchesAll := true

		for _, req := range ctx.TableRequest.Filters {
			// Check custom resolvers first
			var customDef driver.IDriverFilter[T]
			for _, def := range filters {
				if def.GetKey() == req.Name {
					customDef = def
					break
				}
			}

			if customDef != nil && customDef.GetQueryCallback() != nil {
				fn := customDef.GetQueryCallback().(ArrayFilterQuery[T])
				if !fn(item, &ctxTable.FilterQuery{
					Context: ctx.Context,
					Name:    req.Name,
					Value:   req.Value,
				}) {
					matchesAll = false
					break
				}
				continue
			}

			// Fallback: Standard Field Match
			if req.Value == "" {
				continue
			}

			// Reflection setup
			itemValue := reflect.ValueOf(*item)
			if itemValue.Kind() == reflect.Ptr {
				itemValue = itemValue.Elem()
			}

			// Optimization: Use cached index
			if info, ok := fieldMap[req.Name]; ok && info.valid {
				field := itemValue.FieldByIndex(info.index)
				valStr := fastToString(field)
				if !strings.Contains(strings.ToLower(valStr), strings.ToLower(req.Value)) {
					matchesAll = false
					break
				}
			}
		}

		if matchesAll {
			indices[n] = idx
			n++
		}
	}
	return indices[:n]
}

func (d *ArrayDriver[T]) applySorting(data []T, indices []int, columns []driver.IDriverColumn[T], ctx *ctxDriver.Column, fieldMap map[string]fieldCache) {
	if len(ctx.TableRequest.Sort) == 0 {
		return
	}

	// Optimization: Don't copy unless we actually sort
	sortData := ctx.TableRequest.Sort[0]
	if sortData.Direction == enum.SORTNONE {
		return
	}

	var customCol driver.IDriverColumn[T]
	for _, col := range columns {
		if col.GetKey() == sortData.Column {
			customCol = col
			break
		}
	}

	var customSortFn ArraySortQuery[T]
	if customCol != nil && customCol.UsingCustomSortQuery() {
		customSortFn = customCol.GetSortQuery().(ArraySortQuery[T])
	}

	// Look up the field index needed for sorting ONCE
	colIndex, hasIndex := fieldMap[sortData.Column]

	sort.Slice(indices, func(i, j int) bool {
		// Access via index to avoid copy
		itemA := &data[indices[i]]
		itemB := &data[indices[j]]

		if customSortFn != nil {
			return customSortFn(itemA, itemB, &ctxDriver.ColumnSortQueryContext{
				Name:  sortData.Column,
				Value: sortData.Direction,
			})
		}

		if !hasIndex || !colIndex.valid {
			return false
		}

		// Optimization: Direct Index Access
		valA := reflect.ValueOf(*itemA).FieldByIndex(colIndex.index)
		valB := reflect.ValueOf(*itemB).FieldByIndex(colIndex.index)

		// Basic String comparison (Simplest for generic sort)
		// For extreme optimization, you could switch on Kind() here too
		// but fastToString is usually sufficient.
		strA := fastToString(valA)
		strB := fastToString(valB)

		if sortData.Direction == enum.SORTASCENDING {
			return strA < strB
		}
		return strA > strB
	})
}

func (d *ArrayDriver[T]) applySearch(data []T, indices []int, columns []driver.IDriverColumn[T], ctx *ctxDriver.Column, fieldMap map[string]fieldCache) []int {
	if ctx.TableRequest.Search == "" {
		return indices
	}

	searchTerm := strings.ToLower(ctx.TableRequest.Search)

	type searchColInfo struct {
		col      driver.IDriverColumn[T]
		isCustom bool
		customFn ArraySearchQuery[T]
	}

	// Identify which columns are searchable to avoid iterating all columns per row
	searchableCols := make([]searchColInfo, 0)
	for _, col := range columns {
		if col.IsSearchable() {
			info := searchColInfo{col: col}
			if col.UsingCustomSortQuery() {
				if fn, ok := col.GetSortQuery().(ArraySearchQuery[T]); ok {
					info.isCustom = true
					info.customFn = fn
				}
			}
			searchableCols = append(searchableCols, info)
		}
	}

	if len(searchableCols) == 0 {
		return indices
	}

	n := 0
	for _, idx := range indices {
		item := &data[idx]

		var itemValue reflect.Value
		itemValueInitialized := false

		matches := false

		for _, info := range searchableCols {
			if info.isCustom && info.customFn != nil {
				if info.customFn(item, &ctxDriver.ColumnSearchQueryContext{
					Name:  info.col.GetKey(),
					Value: searchTerm,
				}) {
					matches = true
					break
				}
				continue
			}

			if !itemValueInitialized {
				itemValue = reflect.ValueOf(*item)
				if itemValue.Kind() == reflect.Ptr {
					itemValue = itemValue.Elem()
				}
				itemValueInitialized = true
			}

			// Optimization: Cached Index lookup
			if fieldInfo, ok := fieldMap[info.col.GetKey()]; ok && fieldInfo.valid {
				valStr := strings.ToLower(fastToString(itemValue.FieldByIndex(fieldInfo.index)))
				if strings.Contains(valStr, searchTerm) {
					matches = true
					break
				}
			}
		}

		if matches {
			indices[n] = idx
			n++
		}
	}

	return indices[:n]
}

func (d *ArrayDriver[T]) applyPagination(indices []int, ctx *ctxDriver.Column) []int {
	page := ctx.TableRequest.Page
	if page < 1 {
		page = 1
	}

	perPage := ctx.TableRequest.PerPage
	if perPage < 1 {
		perPage = 10
	}

	total := len(indices)
	offset := perPage * (page - 1)

	if offset >= total {
		return []int{}
	}

	end := offset + perPage
	if end > total {
		end = total
	}

	return indices[offset:end]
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

func (d *ArrayDriver[T]) GetName() string         { return d.name }
func (d *ArrayDriver[T]) SupportsFiltering() bool { return true }
func (d *ArrayDriver[T]) SupportsSearching() bool { return true }
func (d *ArrayDriver[T]) SupportsSorting() bool   { return true }
