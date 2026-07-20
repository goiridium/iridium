package slicedriver

import (
	"cmp"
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
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/tools"
	"github.com/iridiumgo/iridium/network/request"
)

// SliceDriver is one potential implementation of a driver — backed by an
// in-memory Go slice.  It supports both []T and []*T as data sources via
// the sliceStore interface and accompanying implementations.
//
// SliceDrivers are great for giving access into in-memory data structures
// that by virtue of the requirements of very rapid access, or prototyping
// staying inside the application, don't live outside of it in a DB, file,
// etc. etc.
//
// All operations take an internal sync.RWMutex so a single driver instance
// is safe to share across goroutines.  The slice itself is taken by
// pointer — mutations through Create/Update/Delete mutate the underlying
// storage in place, so the caller's slice variable stays in sync.
//
// Filter / sort / search callbacks are typed via the ArrayFilterQuery,
// ArraySortQuery, and ArraySearchQuery aliases below — these are the
// signatures end users supply to .Query(...) on filters and to
// .SortQueryUsing / .SearchQueryUsing on columns when the table's
// driver is a SliceDriver.
type SliceDriver[T core.Model] struct {
	store         sliceStore[T]
	mu            *sync.RWMutex
	name          string
	nextID        uint
	globalQueryFn ArrayGlobalQuery[T]
}

// ArrayGlobalQuery is the signature for a global pre-filter that runs
// before any column-level filter / sort / search.  Use it to fold in
// constraints that apply to every query — soft-deleted rows, ownership
// scoping, etc.  Returns the indices of rows that should be considered.
type ArrayGlobalQuery[T core.Model] = func(get func(i int) *T, n int) []int

// ArrayFilterQuery is the signature end users supply to a TextFilter /
// SelectFilter / TabFilter etc. when the table is backed by a
// SliceDriver.  Return true to keep the row, false to drop it.  ctx
// carries the filter's user-supplied value.
type ArrayFilterQuery[T core.Model] = func(data *T, ctx *ctxTable.FilterQuery) bool

// ArraySearchQuery is the signature for a column's .SearchQueryUsing(...)
// callback under SliceDriver.  Return true to include the row in the
// search results.  ctx.Value carries the user's search term.
type ArraySearchQuery[T core.Model] = func(data *T, ctx *ctxDriver.ColumnSearchQueryContext) bool

// ArraySortQuery is the signature for a column's .SortQueryUsing(...)
// callback under SliceDriver.  Return true if a should sort before b
// for the current direction (read ctx.Asc() / ctx.Desc() to branch).
type ArraySortQuery[T core.Model] = func(a, b *T, ctx *ctxDriver.ColumnSortQueryContext) bool

// NewSliceDriver creates a SliceDriver over a slice of values.  Pass
// the address of your slice so the driver can mutate it on
// Create/Update/Delete.  mu may be nil — the driver creates its own
// RWMutex.  Pass an external mutex when the same slice is read from
// other goroutines outside the driver.
func NewSliceDriver[T core.Model](data *[]T, mu *sync.RWMutex) *SliceDriver[T] {
	if mu == nil {
		mu = &sync.RWMutex{}
	}
	return newSliceDriverFromStore[T](valueSliceStore[T]{data: data}, mu)
}

// NewPtrSliceDriver is the pointer-slice variant of NewSliceDriver.
// Use this when your data is naturally *T — typically because the
// model has methods on the pointer receiver and you need stable
// identity across reads.
func NewPtrSliceDriver[T core.Model](data *[]*T, mu *sync.RWMutex) *SliceDriver[T] {
	if mu == nil {
		mu = &sync.RWMutex{}
	}
	return newSliceDriverFromStore[T](ptrSliceStore[T]{data: data}, mu)
}

func newSliceDriverFromStore[T core.Model](store sliceStore[T], mu *sync.RWMutex) *SliceDriver[T] {
	batch.RegisterTypesForDriver[T, ArraySearchQuery[T], ArraySortQuery[T], ArrayFilterQuery[T]]()
	var maxID uint = 0

	if store != nil {
		for i := 0; i < store.Len(); i++ {
			item := store.Get(i)
			if item == nil {
				continue
			}
			if idStr := core.GetID[T](item); idStr != "" {
				if n, err := strconv.ParseUint(idStr, 10, 64); err == nil && uint(n) > maxID {
					maxID = uint(n)
				}
			}
		}
	}

	return &SliceDriver[T]{
		store:  store,
		name:   "array",
		nextID: maxID + 1,
		mu:     mu,
	}
}

func (ad *SliceDriver[T]) GlobalQuery(fn ArrayGlobalQuery[T]) *SliceDriver[T] {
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

// neededEncodeFields returns the set of top-level struct field names the given
// columns reference. A column key (or relationship name) may be a nested path
// like "Address.City"; only the first segment is a real top-level field, so
// that's what we preserve. The model's ID field is always kept. The returned
// nil-or-empty map signals "keep everything" so trimming becomes a no-op.
func neededEncodeFields[T core.Model](columns []driver.IDriverColumn[T]) map[string]struct{} {
	needed := make(map[string]struct{}, len(columns)+1)
	firstSegment := func(s string) string {
		if i := strings.IndexByte(s, '.'); i >= 0 {
			return s[:i]
		}
		return s
	}
	for _, c := range columns {
		if k := firstSegment(c.GetKey()); k != "" {
			needed[k] = struct{}{}
		}
		if rel := firstSegment(c.GetRelationshipName()); rel != "" {
			needed[rel] = struct{}{}
		}
	}
	if idField := core.GetIDFieldName[T](); idField != "" {
		needed[idField] = struct{}{}
	}
	return needed
}

// trimModelForEncode returns a shallow copy of model with relationship-like
// fields (slices, maps, pointers, interfaces) that aren't in needed zeroed out,
// so encoding the copy doesn't traverse large unused nested data. Scalar and
// plain struct fields are left untouched (cheap to encode and may back a
// column). If needed is empty, or model isn't a pointer-to-struct, the original
// is returned unchanged.
func trimModelForEncode[T core.Model](model *T, needed map[string]struct{}) *T {
	if len(needed) == 0 || model == nil {
		return model
	}
	elem := reflect.ValueOf(model).Elem()
	if elem.Kind() != reflect.Struct {
		return model
	}

	t := elem.Type()
	// Decide whether there's anything worth trimming before paying for a copy.
	trimmable := false
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		if _, keep := needed[f.Name]; keep {
			continue
		}
		switch elem.Field(i).Kind() {
		case reflect.Slice, reflect.Map, reflect.Ptr, reflect.Interface:
			trimmable = true
		}
		if trimmable {
			break
		}
	}
	if !trimmable {
		return model
	}

	cp := reflect.New(t)
	cp.Elem().Set(elem) // shallow copy (slice/map headers shared, not deep-copied)
	ce := cp.Elem()
	for i := 0; i < t.NumField(); i++ {
		f := t.Field(i)
		if !f.IsExported() {
			continue
		}
		if _, keep := needed[f.Name]; keep {
			continue
		}
		switch ce.Field(i).Kind() {
		case reflect.Slice, reflect.Map, reflect.Ptr, reflect.Interface:
			ce.Field(i).Set(reflect.Zero(f.Type))
		}
	}
	return cp.Interface().(*T)
}

func (d *SliceDriver[T]) ListQuery(columns []driver.IDriverColumn[T], filters []driver.IDriverFilter[T], ctx *ctxDriver.Column) (*driver.ListQueryResult[T], error) {
	return d.listQuery(columns, filters, ctx, false)
}

func (d *SliceDriver[T]) ListCursorQuery(columns []driver.IDriverColumn[T], filters []driver.IDriverFilter[T], ctx *ctxDriver.Column) (*driver.ListQueryResult[T], error) {
	return d.listQuery(columns, filters, ctx, true)
}

func (d *SliceDriver[T]) listQuery(columns []driver.IDriverColumn[T], filters []driver.IDriverFilter[T], ctx *ctxDriver.Column, cursorPagination bool) (*driver.ListQueryResult[T], error) {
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

	rawColumns, _ := d.getRawColumns(columns)

	// Optimization: Pre-calculate field indices for all columns involved
	fieldMap := getFieldIndices[T](rawColumns)

	// Pipeline: Filter -> Search -> Sort -> Pagination
	resultIndices = d.applyFilters(resultIndices, filters, ctx, fieldMap)
	resultIndices = d.applySearch(resultIndices, columns, ctx, fieldMap)

	totalCount := int64(len(resultIndices))
	var cursorPage *sliceCursorPage
	if cursorPagination {
		var err error
		cursorPage, err = d.applyCursorPagination(resultIndices, columns, ctx, fieldMap)
		if err != nil {
			return nil, err
		}
		resultIndices = cursorPage.indices
	} else {
		d.applySorting(resultIndices, columns, ctx, fieldMap)
		resultIndices = d.applyPagination(resultIndices, ctx)
	}

	// Pre-compute the set of top-level struct fields the table actually reads
	// (column keys + their relationship names + the ID field). Anything else -
	// notably large nested relationship slices the table never digs into - is
	// trimmed off a per-row copy before encoding, so ParseTypeToValues doesn't
	// pay to serialize data that will never be rendered. StateFn callbacks below
	// still receive the ORIGINAL untrimmed model, so cells that compute from a
	// relationship keep working.
	encodeFields := neededEncodeFields[T](columns)

	// Result Construction
	rows := make([]driver.ListQueryResultRow[T], 0, len(resultIndices))
	for rowIndex, idx := range resultIndices {
		model := d.store.Get(idx)
		values, err := form.ParseTypeToValues[T](trimModelForEncode(model, encodeFields))
		if err != nil {
			return nil, err
		}
		var rowData []string
		for _, x := range columns {
			val, ok := values[x.GetKey()]
			// Check for column data from actual model, otherwise set to ""
			cellValue := ""
			if ok {
				cellValue = val[0]
			}
			// Apply any state callbacks attached to this column's cell
			stateCallback := x.GetStateCallback()
			if stateCallback != nil {
				cellValue = stateCallback(cellValue, &ctxDriver.TableCell[T]{
					Column: ctx,
					Model:  d.store.Get(idx),
					Value:  cellValue,
				})
			}
			rowData = append(rowData, cellValue)
		}

		rowCursor := ""
		if cursorPage != nil {
			rowCursor = cursorPage.cursors[rowIndex]
		}
		rows = append(rows, driver.ListQueryResultRow[T]{
			ID:     core.GetID[T](model),
			Data:   rowData,
			Model:  *d.store.Get(idx),
			Cursor: rowCursor,
		})
	}

	result := &driver.ListQueryResult[T]{
		Columns:         rawColumns,
		Rows:            rows,
		Count:           totalCount,
		Page:            int64(ctx.TableRequest.Page),
		Limit:           ctx.TableRequest.PerPage,
		CursorPaginated: cursorPagination,
	}
	if cursorPage != nil {
		result.StartCursor = cursorPage.startCursor
		result.HasNextPage = cursorPage.hasNextPage
		result.HasPreviousPage = cursorPage.hasPreviousPage
	}
	return result, nil
}

func (d *SliceDriver[T]) FindByID(id string, _ ...string) (*T, error) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	if d.store == nil {
		return nil, fmt.Errorf("no data source")
	}

	for i := 0; i < d.store.Len(); i++ {
		item := d.store.Get(i)
		if item == nil {
			continue
		}
		if core.GetID[T](item) == id {
			// Return a copy so callers cannot mutate the store.
			cpy := *item
			return &cpy, nil
		}
	}
	return nil, fmt.Errorf("item with ID %s not found", id)
}
func (d *SliceDriver[T]) Create(v ...*T) ([]*T, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if len(v) == 0 || d.store == nil {
		return nil, fmt.Errorf("invalid args")
	}

	for _, item := range v {
		if item == nil {
			continue
		}
		currentID := core.GetID[T](item)
		if currentID == "" {
			newID := d.nextID
			d.nextID++
			if err := core.SetID[T](item, strconv.FormatUint(uint64(newID), 10)); err != nil {
				return nil, err
			}
		} else {
			if n, err := strconv.ParseUint(currentID, 10, 64); err == nil && uint(n) >= d.nextID {
				d.nextID = uint(n) + 1
			}
		}
		d.store.Append(item)
	}

	return v, nil
}

func (d *SliceDriver[T]) Update(v ...*T) ([]*T, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if len(v) == 0 || d.store == nil {
		return nil, fmt.Errorf("invalid args")
	}

	for _, item := range v {
		if item == nil {
			continue
		}
		id := core.GetID[T](item)
		if id == "" {
			return nil, fmt.Errorf("item does not have an ID field")
		}

		found := false
		for i := 0; i < d.store.Len(); i++ {
			existing := d.store.Get(i)
			if existing == nil {
				continue
			}
			if core.GetID[T](existing) == id {
				d.store.Set(i, item)
				found = true
				break
			}
		}
		if !found {
			return nil, fmt.Errorf("item with ID %s not found", id)
		}
	}

	return v, nil
}

func (d *SliceDriver[T]) Upsert(v ...*T) ([]*T, error) {
	d.mu.Lock()
	defer d.mu.Unlock()

	if len(v) == 0 || d.store == nil {
		return nil, fmt.Errorf("invalid args")
	}

	for _, item := range v {
		if item == nil {
			continue
		}
		id := core.GetID[T](item)

		if id == "" {
			newID := d.nextID
			d.nextID++
			if err := core.SetID[T](item, strconv.FormatUint(uint64(newID), 10)); err != nil {
				return nil, err
			}
			d.store.Append(item)
			continue
		}

		found := false
		for i := 0; i < d.store.Len(); i++ {
			existing := d.store.Get(i)
			if existing == nil {
				continue
			}
			if core.GetID[T](existing) == id {
				d.store.Set(i, item)
				found = true
				break
			}
		}

		if !found {
			d.store.Append(item)
		}

		if n, err := strconv.ParseUint(id, 10, 64); err == nil && uint(n) >= d.nextID {
			d.nextID = uint(n) + 1
		}
	}

	return v, nil
}

func (d *SliceDriver[T]) Delete(v ...*T) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if len(v) == 0 || d.store == nil {
		return fmt.Errorf("invalid args")
	}

	// Build a set for O(1) lookups instead of O(n*m) nested loops
	toDelete := make(map[string]struct{}, len(v))
	for _, item := range v {
		if item != nil {
			toDelete[core.GetID[T](item)] = struct{}{}
		}
	}

	for i := d.store.Len() - 1; i >= 0; i-- {
		item := d.store.Get(i)
		if item == nil {
			continue
		}
		if _, found := toDelete[core.GetID[T](item)]; found {
			d.store.Delete(i)
		}
	}

	return nil
}

func (d *SliceDriver[T]) applyFilters(indices []int, filters []driver.IDriverFilter[T], ctx *ctxDriver.Column, fieldMap map[string]fieldCache) []int {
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

			if customDef != nil && customDef.UsingCustomQueryCallback() {
				queryCallback := customDef.GetQueryCallback()
				if queryCallback == nil {
					continue
				}
				fn, ok := queryCallback.(ArrayFilterQuery[T])
				if !ok {
					logger.Assert(fmt.Sprintf(
						"slicedriver: custom filter callback for %q has wrong type %T, expected ArrayFilterQuery[T] - skipping",
						req.Name, queryCallback,
					))
					continue
				}
				if !fn(item, &ctxTable.FilterQuery{
					Context: ctx.Context,
					Name:    req.Name,
					Values:  req.GetAll(),
				}) {
					matchesAll = false
					break
				}
				continue
			}

			if len(req.Values) == 0 {
				continue
			}

			itemValue := reflect.ValueOf(*item)
			if itemValue.Kind() == reflect.Pointer {
				itemValue = itemValue.Elem()
			}

			if info, ok := fieldMap[req.Name]; ok && info.valid {
				field := itemValue.FieldByIndex(info.index)
				valStr := tools.FastToString(field)
				if !strings.Contains(strings.ToLower(valStr), strings.ToLower(req.Get())) {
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

func (d *SliceDriver[T]) applySorting(indices []int, columns []driver.IDriverColumn[T], ctx *ctxDriver.Column, fieldMap map[string]fieldCache) {
	if len(ctx.TableRequest.Sort) == 0 {
		return
	}

	type sortSpec struct {
		data     request.TableSort
		field    fieldCache
		hasField bool
		custom   ArraySortQuery[T]
	}

	columnMap := make(map[string]driver.IDriverColumn[T], len(columns))
	for _, col := range columns {
		columnMap[col.GetKey()] = col
	}

	specs := make([]sortSpec, 0, len(ctx.TableRequest.Sort))
	for _, sortData := range ctx.TableRequest.Sort {
		if sortData.Direction == enum.SORTNONE {
			continue
		}
		spec := sortSpec{data: sortData}
		spec.field, spec.hasField = fieldMap[sortData.Column]
		if customCol := columnMap[sortData.Column]; customCol != nil && customCol.UsingCustomSortQuery() {
			if fn, ok := customCol.GetSortQuery().(ArraySortQuery[T]); ok {
				spec.custom = fn
			} else {
				logger.Assert(fmt.Sprintf(
					"slicedriver: custom sort callback for column %q has wrong type %T, expected ArraySortQuery[T] - falling back to default",
					sortData.Column, customCol.GetSortQuery(),
				))
			}
		}
		specs = append(specs, spec)
	}
	if len(specs) == 0 {
		return
	}

	sort.SliceStable(indices, func(i, j int) bool {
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

		for _, spec := range specs {
			if spec.custom != nil {
				sortCtx := &ctxDriver.ColumnSortQueryContext{Name: spec.data.Column, Value: spec.data.Direction}
				before := spec.custom(itemA, itemB, sortCtx)
				after := spec.custom(itemB, itemA, sortCtx)
				if before != after {
					return before
				}
				continue
			}
			if !spec.hasField || !spec.field.valid {
				continue
			}

			valA := reflect.ValueOf(*itemA).FieldByIndex(spec.field.index)
			valB := reflect.ValueOf(*itemB).FieldByIndex(spec.field.index)
			cmp := compareReflectValues(valA, valB)
			if cmp == 0 {
				continue
			}
			if spec.data.Direction == enum.SORTASCENDING {
				return cmp < 0
			}
			return cmp > 0
		}

		// Every requested ordering ends in the model ID so equal values remain
		// stable across refreshes and page boundaries.
		cmp := compareIDStrings(core.GetID(itemA), core.GetID(itemB))
		if specs[len(specs)-1].data.Direction == enum.SORTDESCENDING {
			return cmp > 0
		}
		return cmp < 0
	})
}

func compareIDStrings(a, b string) int {
	if strings.HasPrefix(a, "-") || strings.HasPrefix(b, "-") {
		if ai, err := strconv.ParseInt(a, 10, 64); err == nil {
			if bi, err := strconv.ParseInt(b, 10, 64); err == nil {
				return cmp.Compare(ai, bi)
			}
		}
	} else if ai, err := strconv.ParseUint(a, 10, 64); err == nil {
		if bi, err := strconv.ParseUint(b, 10, 64); err == nil {
			return cmp.Compare(ai, bi)
		}
	}
	return strings.Compare(a, b)
}

// compareReflectValues returns -1/0/+1 for the natural ordering between
// the two reflect values. Type-aware so that an int column sorts
// numerically (2 before 10) rather than lexicographically ("10" before
// "2"). Otherwise we just fall back to strings.
func compareReflectValues(a, b reflect.Value) int {
	switch a.Kind() {
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		ai, bi := a.Int(), b.Int()
		switch {
		case ai < bi:
			return -1
		case ai > bi:
			return 1
		}
		return 0
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		ai, bi := a.Uint(), b.Uint()
		switch {
		case ai < bi:
			return -1
		case ai > bi:
			return 1
		}
		return 0
	case reflect.Float32, reflect.Float64:
		af, bf := a.Float(), b.Float()
		switch {
		case af < bf:
			return -1
		case af > bf:
			return 1
		}
		return 0
	case reflect.Bool:
		ab, bb := a.Bool(), b.Bool()
		switch {
		case !ab && bb:
			return -1
		case ab && !bb:
			return 1
		}
		return 0
	}

	// String + everything else: stringify, then attempt numeric coercion
	// before falling back to lexicographic compare. Common case where
	// this matters: a `string` column that holds "10" / "2" / "100" -
	// users always expect numeric ordering even though the underlying
	// type is text.
	sa := tools.FastToString(a)
	sb := tools.FastToString(b)
	if af, ea := strconv.ParseFloat(sa, 64); ea == nil {
		if bf, eb := strconv.ParseFloat(sb, 64); eb == nil {
			switch {
			case af < bf:
				return -1
			case af > bf:
				return 1
			}
			return 0
		}
	}
	switch {
	case sa < sb:
		return -1
	case sa > sb:
		return 1
	}
	return 0
}

func (d *SliceDriver[T]) applySearch(indices []int, columns []driver.IDriverColumn[T], ctx *ctxDriver.Column, fieldMap map[string]fieldCache) []int {
	if ctx.TableRequest.Search == "" {
		return indices
	}

	searchTerm := ctx.TableRequest.Search
	lowerSearchTerm := strings.ToLower(searchTerm)

	type searchColInfo struct {
		col      driver.IDriverColumn[T]
		isCustom bool
		customFn ArraySearchQuery[T]
	}

	searchableCols := make([]searchColInfo, 0)
	for _, col := range columns {
		if col.IsSearchable() {
			info := searchColInfo{col: col}
			if col.UsingCustomSearchQuery() {
				if fn, ok := col.GetSearchQuery().(ArraySearchQuery[T]); ok {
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
				valStr := strings.ToLower(tools.FastToString(itemValue.FieldByIndex(fieldInfo.index)))
				if strings.Contains(valStr, lowerSearchTerm) {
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

func (d *SliceDriver[T]) applyPagination(indices []int, ctx *ctxDriver.Column) []int {
	total := len(indices)
	offset, limit := ctx.PaginationBounds()

	if offset >= total {
		return []int{}
	}

	end := total
	if limit < total-offset {
		end = offset + limit
	}

	return indices[offset:end]
}

func (d *SliceDriver[T]) getRawColumns(columns []driver.IDriverColumn[T]) ([]string, bool) {
	var rawColumns []string
	idField := core.GetIDFieldName[T]()
	if idField == "" {
		idField = "ID"
	}
	idColumnExists := false
	for _, c := range columns {
		if c.GetKey() == idField {
			idColumnExists = true
		}
		rawColumns = append(rawColumns, c.GetKey())
	}
	if !idColumnExists {
		rawColumns = append([]string{idField}, rawColumns...)
	}
	return rawColumns, idColumnExists
}

func (d *SliceDriver[T]) GetName() string         { return d.name }
func (d *SliceDriver[T]) SupportsFiltering() bool { return true }
func (d *SliceDriver[T]) SupportsSearching() bool { return true }
func (d *SliceDriver[T]) SupportsSorting() bool   { return true }
