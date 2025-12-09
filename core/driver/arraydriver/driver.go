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
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/enum"
)

type ArrayDriver[T core.Model] struct {
	data   *[]T
	mu     sync.RWMutex // Mutex to protect data and nextID
	name   string
	nextID uint
}

type ArrayFilterQuery[T core.Model] = func(data *T, ctx *context.FilterQueryContext) bool
type ArraySearchQuery[T core.Model] = func(data *T, ctx *context.ColumnSearchQueryContext) bool
type ArraySortQuery[T core.Model] = func(a, b *T, ctx *context.ColumnSortQueryContext) bool

// TODO - need a registry to avoid multiple mu locks per instantiation breaking things.
func NewArrayDriver[T core.Model](data *[]T) *ArrayDriver[T] {
	batch.RegisterTypesForDriver[T, ArraySearchQuery[T], ArraySortQuery[T], ArrayFilterQuery[T]]()
	var maxID uint = 0

	if data != nil {
		d := *data
		for i := range d {
			if id := (d[i]).GetId(); id > maxID {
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
	// Read lock: Allows concurrent ListQuery calls, but blocks Create/Update
	d.mu.RLock()
	defer d.mu.RUnlock()

	if d.data == nil {
		return nil, fmt.Errorf("no data source initialized")
	}

	// Access the raw data slice
	data := *d.data
	totalLen := len(data)

	resultIndices := make([]int, totalLen)
	for i := 0; i < totalLen; i++ {
		resultIndices[i] = i
	}

	rawColumns, idColumnExists := d.getRawColumns(columns)
	fieldMap := getFieldIndices[T](rawColumns)

	// Filters -> search -> sorting
	resultIndices = d.applyFilters(data, resultIndices, filters, ctx, fieldMap)
	resultIndices = d.applySearch(data, resultIndices, columns, ctx, fieldMap)
	d.applySorting(data, resultIndices, columns, ctx, fieldMap)

	// Pagination
	totalCount := int64(len(resultIndices))
	resultIndices = d.applyPagination(resultIndices, ctx)

	// Lock and convert filtered ids into actual types for consumption elsewhere (like in column callbacks)
	rows := make([]driver.ListQueryResultRow[T], 0, len(resultIndices))
	for _, idx := range resultIndices {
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

func (d *ArrayDriver[T]) FindByID(id string) (*T, error) {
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
	for i := range data {
		if uint64((data[i]).GetId()) == targetID {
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

	if (*v).GetId() == 0 {
		val := reflect.ValueOf(v).Elem()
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
		if (*v).GetId() >= d.nextID {
			d.nextID = (*v).GetId() + 1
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

	id := (*v).GetId()
	if id == 0 {
		return nil, fmt.Errorf("item does not have an ID field")
	}
	data := *d.data

	for i := range data {
		if (data[i]).GetId() == id {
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

	id := (*v).GetId()
	if id == 0 {
		// Setting ID...
		val := reflect.ValueOf(v).Elem()
		idField := val.FieldByName("ID")
		if !idField.IsValid() {
			idField = val.FieldByName("Id")
			if !idField.IsValid() {
				idField = val.FieldByName("id")
				if !idField.IsValid() {
					return nil, fmt.Errorf("model does not have an ID field")
				}
			}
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
		*d.data = append(*d.data, *v)
		return v, nil
	}

	// Update Logic
	data := *d.data
	for i := range data {
		if (data[i]).GetId() == id {
			(*d.data)[i] = *v
			return v, nil
		}
	}

	// If ID exists but not found (rare), or provided ID needs creation
	*d.data = append(*d.data, *v)
	// Update nextID if we manually inserted a high ID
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

	id := (*v).GetId()
	data := *d.data

	for i := range data {
		if (data[i]).GetId() == id {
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

	toDelete := make(map[uint64]struct{}, len(vs))
	for i := range vs {
		toDelete[uint64(vs[i].GetId())] = struct{}{}
	}

	data := *d.data
	n := 0
	for _, item := range data {
		if _, found := toDelete[uint64((item).GetId())]; !found {
			data[n] = item
			n++
		}
	}

	*d.data = data[:n]
	return nil
}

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

		var strValue string
		if info, ok := fieldMap[colName]; ok && info.valid {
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

func (d *ArrayDriver[T]) applyFilters(data []T, indices []int, filters []driver.IDriverFilter[T], ctx *context.ColumnContext, fieldMap map[string]fieldCache) []int {
	if len(ctx.TableRequest.Filters) == 0 {
		return indices
	}

	n := 0
	for _, idx := range indices {
		item := &data[idx]

		matchesAll := true

		for _, req := range ctx.TableRequest.Filters {
			// Check for custom filters first
			var customDef driver.IDriverFilter[T]
			for _, def := range filters {
				if def.GetKey() == req.Name {
					customDef = def
					break
				}
			}

			if customDef != nil && customDef.GetQueryCallback() != nil {
				fn := customDef.GetQueryCallback().(ArrayFilterQuery[T])
				if !fn(item, &context.FilterQueryContext{
					Context: ctx.Context,
					Name:    req.Name,
					Value:   req.Value,
				}) {
					matchesAll = false
					break
				}
				// If custom filter passed, continue to next filter req
				continue
			}

			// Fallback to  Reflection Filter
			if req.Value == "" {
				continue
			}

			itemValue := reflect.ValueOf(*item) // Reflection still needs value, unavoidable for generic access
			if itemValue.Kind() == reflect.Ptr {
				itemValue = itemValue.Elem()
			}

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

func (d *ArrayDriver[T]) applySorting(data []T, indices []int, columns []driver.IDriverColumn[T], ctx *context.ColumnContext, fieldMap map[string]fieldCache) {
	if len(ctx.TableRequest.Sort) == 0 {
		return
	}
	sortData := ctx.TableRequest.Sort[0]
	if sortData.Direction == enum.SORTNONE {
		return
	}

	// Check for Custom Sort
	var customCol driver.IDriverColumn[T]
	for _, col := range columns {
		if col.GetKey() == sortData.Column {
			customCol = col
			break
		}
	}

	// Prepare Custom Sort Function if it exists
	var customSortFn ArraySortQuery[T]
	if customCol != nil && customCol.UsingCustomSortQuery() {
		customSortFn = customCol.GetSortQuery().(ArraySortQuery[T])
	}

	// Prepare Standard Index info if needed
	colIndex, hasIndex := fieldMap[sortData.Column]

	sort.Slice(indices, func(i, j int) bool {
		// Zero Copy Pointers
		itemA := &data[indices[i]]
		itemB := &data[indices[j]]

		// Use Custom Logic
		if customSortFn != nil {
			// User is expected to handle asc, desc, etc.
			return customSortFn(itemA, itemB, &context.ColumnSortQueryContext{
				Name:  sortData.Column,
				Value: sortData.Direction,
			})

		}

		// Standard Logic
		if !hasIndex || !colIndex.valid {
			return false
		}

		// Fallback to using reflection logic
		valA := reflect.ValueOf(*itemA).FieldByIndex(colIndex.index)
		valB := reflect.ValueOf(*itemB).FieldByIndex(colIndex.index)

		strA := fastToString(valA)
		strB := fastToString(valB)

		if sortData.Direction == enum.SORTASCENDING {
			return strA < strB
		}
		return strA > strB
	})
}
func (d *ArrayDriver[T]) applySearch(data []T, indices []int, columns []driver.IDriverColumn[T], ctx *context.ColumnContext, fieldMap map[string]fieldCache) []int {
	if ctx.TableRequest.Search == "" {
		return indices
	}

	searchTerm := strings.ToLower(ctx.TableRequest.Search)

	type searchColInfo struct {
		col      driver.IDriverColumn[T]
		isCustom bool
		customFn ArraySearchQuery[T]
	}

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

		// Check every searchable column
		for _, info := range searchableCols {

			// Custom search query handling
			if info.isCustom && info.customFn != nil {
				if info.customFn(item, &context.ColumnSearchQueryContext{
					Name:  info.col.GetKey(),
					Value: searchTerm,
				}) {
					matches = true
					break // Found a match, stop checking other columns
				}
				continue
			}

			// No custom - fallback to reflection
			if !itemValueInitialized {
				itemValue = reflect.ValueOf(*item)
				if itemValue.Kind() == reflect.Ptr {
					itemValue = itemValue.Elem()
				}
				itemValueInitialized = true
			}

			if fieldInfo, ok := fieldMap[info.col.GetKey()]; ok && fieldInfo.valid {
				valStr := strings.ToLower(fastToString(itemValue.FieldByIndex(fieldInfo.index)))
				if strings.Contains(valStr, searchTerm) {
					matches = true
					break // Found a match, stop checking other columns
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

func (d *ArrayDriver[T]) applyPagination(indices []int, ctx *context.ColumnContext) []int {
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
		// Requesting a page beyond the data limit -> Return empty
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
