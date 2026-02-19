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
	store         sliceStore[T]
	mu            sync.RWMutex
	name          string
	nextID        uint
	globalQueryFn ArrayGlobalQuery[T]
}

type ArrayGlobalQuery[T core.Model] = func(get func(i int) *T, n int) []int
type ArrayFilterQuery[T core.Model] = func(data *T, ctx *ctxTable.FilterQuery) bool
type ArraySearchQuery[T core.Model] = func(data *T, ctx *ctxDriver.ColumnSearchQueryContext) bool
type ArraySortQuery[T core.Model] = func(a, b *T, ctx *ctxDriver.ColumnSortQueryContext) bool

func NewArrayDriver[T core.Model](data *[]T) *ArrayDriver[T] {
	return newArrayDriverFromStore[T](valueSliceStore[T]{data: data})
}

func NewPtrArrayDriver[T core.Model](data *[]*T) *ArrayDriver[T] {
	return newArrayDriverFromStore[T](ptrSliceStore[T]{data: data})
}

func newArrayDriverFromStore[T core.Model](store sliceStore[T]) *ArrayDriver[T] {
	batch.RegisterTypesForDriver[T, ArraySearchQuery[T], ArraySortQuery[T], ArrayFilterQuery[T]]()
	var maxID uint = 0

	if store != nil {
		for i := 0; i < store.Len(); i++ {
			item := store.Get(i)
			if item == nil {
				continue
			}
			if id := core.GetID[T](item); id > maxID {
				maxID = id
			}
		}
	}

	return &ArrayDriver[T]{
		store:  store,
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
	if baseType.Kind() == reflect.Pointer {
		baseType = baseType.Elem()
	}

	for _, colName := range columns {
		parts := strings.Split(colName, ".")
		var finalIndex []int
		currentType := baseType
		isValid := true

		for _, part := range parts {
			// Handle pointers in the chain
			if currentType.Kind() == reflect.Pointer {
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

	if d.store == nil {
		return nil, fmt.Errorf("no data source initialized")
	}

	totalLen := d.store.Len()

	// Pre-allocate pipeline slice
	resultIndices := make([]int, totalLen)
	for i := 0; i < totalLen; i++ {
		resultIndices[i] = i
	}

	// Global query (works for both []T and []*T by operating on indices via store.Get)
	if d.globalQueryFn != nil {
		resultIndices = d.globalQueryFn(d.store.Get, totalLen)
	}

	rawColumns, idColumnExists := d.getRawColumns(columns)

	// Optimization: Pre-calculate field indices for all columns involved
	fieldMap := getFieldIndices[T](rawColumns)

	// Pipeline: Filter -> Search -> Sort -> Pagination
	resultIndices = d.applyFilters(resultIndices, filters, ctx, fieldMap)
	resultIndices = d.applySearch(resultIndices, columns, ctx, fieldMap)
	d.applySorting(resultIndices, columns, ctx, fieldMap)

	totalCount := int64(len(resultIndices))
	resultIndices = d.applyPagination(resultIndices, ctx)

	// Result Construction
	rows := make([]driver.ListQueryResultRow[T], 0, len(resultIndices))
	for _, idx := range resultIndices {
		item := d.store.Get(idx)
		if item == nil {
			continue
		}
		rows = append(rows, d.convertToRow(item, rawColumns, idColumnExists, fieldMap))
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

	if d.store == nil {
		return nil, fmt.Errorf("no data source")
	}

	targetID, err := strconv.ParseUint(id, 10, 64)
	if err != nil {
		return nil, fmt.Errorf("invalid ID format: %v", err)
	}

	for i := 0; i < d.store.Len(); i++ {
		item := d.store.Get(i)
		if item == nil {
			continue
		}
		if uint64(core.GetID[T](item)) == targetID {
			return item, nil
		}
	}
	return nil, fmt.Errorf("item with ID %s not found", id)
}

func (d *ArrayDriver[T]) Create(v *T) (*T, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if v == nil || d.store == nil {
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

	d.store.Append(v)
	return v, nil
}

func (d *ArrayDriver[T]) Update(v *T) (*T, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if v == nil || d.store == nil {
		return nil, fmt.Errorf("invalid args")
	}

	id := core.GetID[T](v)
	if id == 0 {
		return nil, fmt.Errorf("item does not have an ID field")
	}

	for i := 0; i < d.store.Len(); i++ {
		item := d.store.Get(i)
		if item == nil {
			continue
		}
		if core.GetID[T](item) == id {
			d.store.Set(i, v)
			return v, nil
		}
	}
	return nil, fmt.Errorf("item with ID %d not found", id)
}

func (d *ArrayDriver[T]) Upsert(v *T) (*T, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if v == nil || d.store == nil {
		return nil, fmt.Errorf("model is nil")
	}

	id := core.GetID[T](v)

	if id == 0 {
		newID := d.nextID
		d.nextID++
		if err := core.SetID[T](v, newID); err != nil {
			return nil, err
		}
		d.store.Append(v)
		return v, nil
	}

	for i := 0; i < d.store.Len(); i++ {
		item := d.store.Get(i)
		if item == nil {
			continue
		}
		if core.GetID[T](item) == id {
			d.store.Set(i, v)
			return v, nil
		}
	}

	d.store.Append(v)
	if id >= d.nextID {
		d.nextID = id + 1
	}
	return v, nil
}

func (d *ArrayDriver[T]) Delete(v *T) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if v == nil || d.store == nil {
		return fmt.Errorf("invalid args")
	}

	id := core.GetID[T](v)

	for i := 0; i < d.store.Len(); i++ {
		item := d.store.Get(i)
		if item == nil {
			continue
		}
		if core.GetID[T](item) == id {
			d.store.Delete(i)
			return nil
		}
	}
	return fmt.Errorf("item with ID %d not found", id)
}

func (d *ArrayDriver[T]) BulkDelete(vs []T) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.store == nil || len(vs) == 0 {
		return nil
	}

	toDelete := make(map[uint64]struct{}, len(vs))
	for i := range vs {
		toDelete[uint64(core.GetID[T](&vs[i]))] = struct{}{}
	}

	// Efficient in-place compaction depends on the concrete backing slice type.
	switch s := d.store.(type) {
	case valueSliceStore[T]:
		if s.data == nil {
			return nil
		}

		data := *s.data
		n := 0
		for i := range data {
			if _, found := toDelete[uint64(core.GetID[T](&data[i]))]; !found {
				data[n] = data[i]
				n++
			}
		}
		*s.data = data[:n]
		return nil

	case ptrSliceStore[T]:
		if s.data == nil {
			return nil
		}

		data := *s.data
		n := 0
		for i := range data {
			if data[i] == nil {
				continue
			}
			if _, found := toDelete[uint64(core.GetID[T](data[i]))]; !found {
				data[n] = data[i]
				n++
			}
		}
		*s.data = data[:n]
		return nil

	default:
		// Safe fallback (O(n^2) worst-case due to shifting), should not happen unless a new store type is added.
		for i := d.store.Len() - 1; i >= 0; i-- {
			item := d.store.Get(i)
			if item == nil {
				d.store.Delete(i)
				continue
			}
			if _, found := toDelete[uint64(core.GetID[T](item))]; found {
				d.store.Delete(i)
			}
		}
		return nil
	}
}

// --- Helpers ---

func (d *ArrayDriver[T]) convertToRow(item *T, rawColumns []string, idColumnExists bool, fieldMap map[string]fieldCache) driver.ListQueryResultRow[T] {
	rowID := strconv.FormatUint(uint64(core.GetID[T](item)), 10)

	rowData := make([]string, 0, len(rawColumns))

	// Prepare reflection once
	itemValue := reflect.ValueOf(*item)
	if itemValue.Kind() == reflect.Pointer {
		itemValue = itemValue.Elem()
	}

	for _, colName := range rawColumns {
		if colName == "ID" && !idColumnExists {
			continue
		}

		// Optimization: Use Cached Index
		var strValue string
		if info, ok := fieldMap[colName]; ok && info.valid {
			fieldValue := itemValue.FieldByIndex(info.index)
			strValue = fastToString(fieldValue)
		} else {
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

func (d *ArrayDriver[T]) applyFilters(indices []int, filters []driver.IDriverFilter[T], ctx *ctxDriver.Column, fieldMap map[string]fieldCache) []int {
	if len(ctx.TableRequest.Filters) == 0 {
		return indices
	}

	n := 0
	for _, idx := range indices {
		item := d.store.Get(idx)
		if item == nil {
			continue
		}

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

			if req.Value == "" {
				continue
			}

			itemValue := reflect.ValueOf(*item)
			if itemValue.Kind() == reflect.Pointer {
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

func (d *ArrayDriver[T]) applySorting(indices []int, columns []driver.IDriverColumn[T], ctx *ctxDriver.Column, fieldMap map[string]fieldCache) {
	if len(ctx.TableRequest.Sort) == 0 {
		return
	}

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

	colIndex, hasIndex := fieldMap[sortData.Column]

	sort.Slice(indices, func(i, j int) bool {
		itemA := d.store.Get(indices[i])
		itemB := d.store.Get(indices[j])

		// Decide where nils go; here we push nils to the end.
		if itemA == nil && itemB == nil {
			return false
		}
		if itemA == nil {
			return false
		}
		if itemB == nil {
			return true
		}

		if customSortFn != nil {
			return customSortFn(itemA, itemB, &ctxDriver.ColumnSortQueryContext{
				Name:  sortData.Column,
				Value: sortData.Direction,
			})
		}

		if !hasIndex || !colIndex.valid {
			return false
		}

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

func (d *ArrayDriver[T]) applySearch(indices []int, columns []driver.IDriverColumn[T], ctx *ctxDriver.Column, fieldMap map[string]fieldCache) []int {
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
		item := d.store.Get(idx)
		if item == nil {
			continue
		}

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
				if itemValue.Kind() == reflect.Pointer {
					itemValue = itemValue.Elem()
				}
				itemValueInitialized = true
			}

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
	page := max(ctx.TableRequest.Page, 1)

	perPage := ctx.TableRequest.PerPage
	if perPage < 1 {
		perPage = 10
	}

	total := len(indices)
	offset := perPage * (page - 1)

	if offset >= total {
		return []int{}
	}

	end := min(offset+perPage, total)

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
