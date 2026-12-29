package slicedriver

import (
	"cmp"
	"context"
	"database/sql"
	sqldriver "database/sql/driver"
	"fmt"
	"iter"
	"math"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/tools"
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
type SliceDriver[T core.Model] struct {
	store         sliceStore[T]
	mu            *sync.RWMutex
	configMu      sync.RWMutex
	nextID        *uint
	globalQueryFn SliceGlobalQuery[T]
	queries       customQueries
}

// customQueries are a driver's WithFilter, WithSearch and WithSort queries,
// taking their models as any holding a *T, so the code that runs a query is
// the same for every model.
type customQueries struct {
	filters  map[string]func(item any, filter driver.Filter) bool
	searches map[string]func(item any, search driver.Search) bool
	sorts    map[string]func(a, b any, sort driver.Sort) bool
}

// SliceGlobalQuery is the signature for a global pre-filter that runs
// before any column-level filter / sort / search.  Use it to fold in
// constraints that apply to every query — soft-deleted rows, ownership
// scoping, etc.  Returns the indices of rows that should be considered.
type SliceGlobalQuery[T core.Model] = func(get func(i int) *T, n int) []int

// SliceFilterQuery returns true when the model satisfies a named filter.
type SliceFilterQuery[T core.Model] = func(data *T, filter driver.Filter) bool

// SliceSearchQuery returns true when the model matches a named search field.
type SliceSearchQuery[T core.Model] = func(data *T, search driver.Search) bool

// SliceSortQuery returns true when a should be ordered before b.
type SliceSortQuery[T core.Model] = func(a, b *T, sort driver.Sort) bool

// New creates a SliceDriver over a slice of values.  Pass
// the address of your slice so the driver can mutate it on
// Create/Update/Delete.  mu may be nil — the driver creates its own
// RWMutex.  Pass an external mutex when the same slice is read from
// other goroutines outside the driver.
func New[T core.Model](data *[]T, mu *sync.RWMutex) *SliceDriver[T] {
	if mu == nil {
		mu = &sync.RWMutex{}
	}
	return newSliceDriverFromStore[T](valueSliceStore[T]{data: data}, mu)
}

// NewPtr is the pointer-slice variant of New.
// Use this when your data is naturally *T — typically because the
// model has methods on the pointer receiver and you need stable
// identity across reads. Create, Update and Upsert store the pointers they
// are given, so a model changed after the call changes the stored record,
// outside the driver's lock: don't change a model once it is saved, or pass a
// copy.
func NewPtr[T core.Model](data *[]*T, mu *sync.RWMutex) *SliceDriver[T] {
	if mu == nil {
		mu = &sync.RWMutex{}
	}
	return newSliceDriverFromStore[T](ptrSliceStore[T]{data: data}, mu)
}

func newSliceDriverFromStore[T core.Model](store sliceStore[T], mu *sync.RWMutex) *SliceDriver[T] {
	var maxID uint = 0

	if store != nil && !store.isNil() {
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
	} else {
		store = nil
	}

	nextID := maxID + 1
	return &SliceDriver[T]{
		store:  store,
		nextID: &nextID,
		mu:     mu,
		queries: customQueries{
			filters:  make(map[string]func(item any, filter driver.Filter) bool),
			searches: make(map[string]func(item any, search driver.Search) bool),
			sorts:    make(map[string]func(a, b any, sort driver.Sort) bool),
		},
	}
}

// WithGlobalQuery configures this driver and returns it for fluent chaining.
// Configuration is applied to the receiver even when the returned value is ignored.
func (d *SliceDriver[T]) WithGlobalQuery(fn SliceGlobalQuery[T]) *SliceDriver[T] {
	d.configMu.Lock()
	d.globalQueryFn = fn
	d.configMu.Unlock()
	return d
}

// WithFilter configures a named filter on this driver and returns it for fluent chaining.
// It replaces the default filter for that name (see driver.Filter), for example
// for a partial match or a date range.
func (d *SliceDriver[T]) WithFilter(name string, query SliceFilterQuery[T]) *SliceDriver[T] {
	d.configMu.Lock()
	d.queries.filters[name] = func(item any, filter driver.Filter) bool { return query(item.(*T), filter) }
	d.configMu.Unlock()
	return d
}

// WithSearch configures a named search on this driver and returns it for fluent chaining.
func (d *SliceDriver[T]) WithSearch(name string, query SliceSearchQuery[T]) *SliceDriver[T] {
	d.configMu.Lock()
	d.queries.searches[name] = func(item any, search driver.Search) bool { return query(item.(*T), search) }
	d.configMu.Unlock()
	return d
}

// WithSort configures a named sort on this driver and returns it for fluent chaining.
func (d *SliceDriver[T]) WithSort(name string, query SliceSortQuery[T]) *SliceDriver[T] {
	d.configMu.Lock()
	d.queries.sorts[name] = func(a, b any, sort driver.Sort) bool { return query(a.(*T), b.(*T), sort) }
	d.configMu.Unlock()
	return d
}

// scoped yields the index of each row visible through the global query, in
// the order scopedIndices lists them. With no global query that is every
// row, and it walks the store without building the list: a lookup by ID
// otherwise allocated a slice as long as the store.
func (d *SliceDriver[T]) scoped() iter.Seq[int] {
	return func(yield func(int) bool) {
		if d.store == nil {
			return
		}
		if d.globalQueryFn == nil {
			for i := range d.store.Len() {
				if !yield(i) {
					return
				}
			}
			return
		}
		for _, index := range d.scopedIndices() {
			if !yield(index) {
				return
			}
		}
	}
}

// scopedIndices returns the rows visible through the driver's global query.
// Global visibility is an invariant for existing records, so record lookup and
// mutations must use the same index set as list queries.
func (d *SliceDriver[T]) scopedIndices() []int {
	if d.store == nil {
		return nil
	}

	totalLen := d.store.Len()
	indices := make([]int, 0, totalLen)
	if d.globalQueryFn == nil {
		for i := 0; i < totalLen; i++ {
			indices = append(indices, i)
		}
		return indices
	}

	seen := make(map[int]struct{}, totalLen)
	for _, index := range d.globalQueryFn(d.store.Get, totalLen) {
		if index < 0 || index >= totalLen {
			continue
		}
		if _, exists := seen[index]; exists {
			continue
		}
		seen[index] = struct{}{}
		indices = append(indices, index)
	}
	return indices
}

// scopedIndexByID maps the ID of each row visible through the global query to
// that row's index. A row outside the scope can share an ID with a visible
// one, so writes go to these indices rather than to the first row in the
// store with the ID.
func (d *SliceDriver[T]) scopedIndexByID() map[string]int {
	indices := make(map[string]int)
	for index := range d.scoped() {
		item := d.store.Get(index)
		if item == nil {
			continue
		}
		id := core.GetID[T](item)
		if _, seen := indices[id]; !seen {
			indices[id] = index
		}
	}
	return indices
}

// fieldCache stores the index path for a field to avoid name lookups in loops
type fieldCache struct {
	index []int
	typ   reflect.Type
	valid bool
}

// getFieldIndices pre-calculates reflection data for columns of the model
// type baseType.
func getFieldIndices(baseType reflect.Type, columns []string) map[string]fieldCache {
	cache := make(map[string]fieldCache, len(columns))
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
			// Unexported fields cannot be read through reflection without
			// panicking, so they are never queryable. Embedded structs stay
			// traversable because their exported fields are promoted.
			if !ok || (!field.IsExported() && !field.Anonymous) {
				isValid = false
				break
			}

			// Append the index for this level
			finalIndex = append(finalIndex, field.Index...)
			currentType = field.Type
		}

		if isValid {
			cache[colName] = fieldCache{index: finalIndex, typ: currentType, valid: true}
		} else {
			cache[colName] = fieldCache{valid: false}
		}
	}
	return cache
}

func (d *SliceDriver[T]) Query(ctx context.Context, request driver.Query) (*driver.Page[T], error) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	d.configMu.RLock()
	defer d.configMu.RUnlock()

	if ctx == nil {
		return nil, fmt.Errorf("context is nil")
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if d.store == nil {
		return nil, fmt.Errorf("no data source initialized")
	}

	// Global visibility is applied before column-level filtering, sorting, and
	// pagination. The same helper is used by record operations below.
	resultIndices := d.scopedIndices()

	fieldNames := make([]string, 0, len(request.Fields)+len(request.Filters)+len(request.Search.Fields)+len(request.Sorts))
	for _, field := range request.Fields {
		fieldNames = append(fieldNames, field.Name)
	}
	for _, filter := range request.Filters {
		fieldNames = append(fieldNames, filter.Name)
	}
	fieldNames = append(fieldNames, request.Search.Fields...)
	for _, sort := range request.Sorts {
		fieldNames = append(fieldNames, sort.Field)
	}
	modelType := reflect.TypeFor[T]()
	fieldMap := getFieldIndices(modelType, fieldNames)
	if err := checkDefaultFilters(request.Filters, fieldMap, d.queries, modelType); err != nil {
		return nil, err
	}

	// Pipeline: Filter -> Search -> Sort -> Pagination
	row := d.row
	resultIndices = applyFilters(resultIndices, row, request, fieldMap, d.queries)
	resultIndices = applySearch(resultIndices, row, request, fieldMap, d.queries)
	applySorting(resultIndices, row, request, fieldMap, d.queries)

	totalCount := int64(len(resultIndices))
	resultIndices = applyPagination(resultIndices, request.Offset, request.Limit)

	models := make([]T, 0, len(resultIndices))
	for _, idx := range resultIndices {
		model := d.store.Get(idx)
		if model != nil {
			models = append(models, *model)
		}
	}

	return &driver.Page[T]{
		Models: models,
		Total:  totalCount,
	}, nil
}

func (d *SliceDriver[T]) FindByID(ctx context.Context, id string, _ ...string) (*T, error) {
	if ctx == nil {
		return nil, fmt.Errorf("context is nil")
	}
	d.mu.RLock()
	defer d.mu.RUnlock()
	d.configMu.RLock()
	defer d.configMu.RUnlock()

	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if d.store == nil {
		return nil, fmt.Errorf("no data source")
	}

	for index := range d.scoped() {
		item := d.store.Get(index)
		if item == nil {
			continue
		}
		if core.GetID[T](item) == id {
			// Return a copy so callers cannot mutate the store.
			cpy := *item
			return &cpy, nil
		}
	}
	return nil, fmt.Errorf("item with ID %s %w", id, driver.ErrNotFound)
}

// LookupDriver is the driver FindByIDs looks records up for (see
// driver.IFindByIDs).
func (d *SliceDriver[T]) LookupDriver() driver.IDriver[T] {
	return d
}

// FindByIDs returns the records among ids within the driver's scope, in the
// order of ids (see driver.IFindByIDs).
func (d *SliceDriver[T]) FindByIDs(ctx context.Context, ids []string, _ ...string) ([]*T, error) {
	if ctx == nil {
		return nil, fmt.Errorf("context is nil")
	}
	d.mu.RLock()
	defer d.mu.RUnlock()
	d.configMu.RLock()
	defer d.configMu.RUnlock()

	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if d.store == nil {
		return nil, fmt.Errorf("no data source")
	}

	position := make(map[string]int, len(ids))
	for i, id := range ids {
		if _, seen := position[id]; !seen {
			position[id] = i
		}
	}
	found := make([]*T, len(ids))
	for index := range d.scoped() {
		item := d.store.Get(index)
		if item == nil {
			continue
		}
		if at, ok := position[core.GetID[T](item)]; ok && found[at] == nil {
			// A copy, so callers cannot mutate the store.
			cpy := *item
			found[at] = &cpy
		}
	}
	result := make([]*T, 0, len(ids))
	for _, item := range found {
		if item != nil {
			result = append(result, item)
		}
	}
	return result, nil
}

// syncNextID moves the next ID past every numeric ID in the store, so that a
// record appended to the slice outside the driver doesn't have its ID handed
// out again. Call it with the write lock held.
func (d *SliceDriver[T]) syncNextID() {
	for i := 0; i < d.store.Len(); i++ {
		if stored := d.store.Get(i); stored != nil {
			if n, err := strconv.ParseUint(core.GetID[T](stored), 10, 64); err == nil && uint(n) >= *d.nextID {
				*d.nextID = uint(n) + 1
			}
		}
	}
}

func (d *SliceDriver[T]) Create(ctx context.Context, v ...*T) ([]*T, error) {
	if ctx == nil {
		return nil, fmt.Errorf("context is nil")
	}
	d.mu.Lock()
	defer d.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(v) == 0 || d.store == nil {
		return nil, fmt.Errorf("invalid args")
	}

	// Reject explicit IDs that already exist (or repeat within v) before
	// anything is appended, so a failed Create leaves the store unchanged.
	existing := make(map[string]struct{}, d.store.Len())
	for i := 0; i < d.store.Len(); i++ {
		if stored := d.store.Get(i); stored != nil {
			existing[core.GetID[T](stored)] = struct{}{}
		}
	}
	for _, item := range v {
		if item == nil {
			continue
		}
		id := core.GetID[T](item)
		if !idAssigned[T](id) {
			continue
		}
		if _, duplicate := existing[id]; duplicate {
			return nil, fmt.Errorf("item with ID %s already exists", id)
		}
		existing[id] = struct{}{}
	}

	// Every record has its ID before the first is stored, for the same reason.
	d.syncNextID()
	for _, item := range v {
		if item == nil {
			continue
		}
		currentID := core.GetID[T](item)
		if !idAssigned[T](currentID) {
			if err := d.number(item); err != nil {
				return nil, err
			}
		} else if n, err := strconv.ParseUint(currentID, 10, 64); err == nil && uint(n) >= *d.nextID {
			*d.nextID = uint(n) + 1
		}
	}
	for _, item := range v {
		if item != nil {
			d.store.Append(item)
		}
	}

	return v, nil
}

func (d *SliceDriver[T]) Update(ctx context.Context, v ...*T) ([]*T, error) {
	if ctx == nil {
		return nil, fmt.Errorf("context is nil")
	}
	d.mu.Lock()
	defer d.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(v) == 0 || d.store == nil {
		return nil, fmt.Errorf("invalid args")
	}
	d.configMu.RLock()
	defer d.configMu.RUnlock()
	visible := d.scopedIndexByID()

	for _, item := range v {
		if item == nil {
			continue
		}
		id := core.GetID[T](item)
		if id == "" {
			return nil, fmt.Errorf("item does not have an ID field")
		}
		index, ok := visible[id]
		if !ok {
			return nil, fmt.Errorf("item with ID %s %w in driver scope", id, driver.ErrNotFound)
		}
		d.store.Set(index, item)
	}

	return v, nil
}

func (d *SliceDriver[T]) Upsert(ctx context.Context, v ...*T) ([]*T, error) {
	if ctx == nil {
		return nil, fmt.Errorf("context is nil")
	}
	d.mu.Lock()
	defer d.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return nil, err
	}
	if len(v) == 0 || d.store == nil {
		return nil, fmt.Errorf("invalid args")
	}
	d.configMu.RLock()
	defer d.configMu.RUnlock()
	visible := d.scopedIndexByID()
	d.syncNextID()

	for _, item := range v {
		if item == nil {
			continue
		}
		id := core.GetID[T](item)

		if !idAssigned[T](id) {
			if err := d.number(item); err != nil {
				return nil, err
			}
			d.store.Append(item)
			continue
		}

		if index, ok := visible[id]; ok {
			d.store.Set(index, item)
		} else {
			for i := 0; i < d.store.Len(); i++ {
				existing := d.store.Get(i)
				if existing != nil && core.GetID[T](existing) == id {
					return nil, fmt.Errorf("item with ID %s %w in driver scope", id, driver.ErrNotFound)
				}
			}
			d.store.Append(item)
		}

		if n, err := strconv.ParseUint(id, 10, 64); err == nil && uint(n) >= *d.nextID {
			*d.nextID = uint(n) + 1
		}
	}

	return v, nil
}

func (d *SliceDriver[T]) Delete(ctx context.Context, v ...*T) error {
	if ctx == nil {
		return fmt.Errorf("context is nil")
	}
	d.mu.Lock()
	defer d.mu.Unlock()

	if err := ctx.Err(); err != nil {
		return err
	}
	if d.store == nil {
		return fmt.Errorf("invalid args")
	}
	// Every model must name a record before anything is deleted, as in the
	// GORM driver.
	ids := make([]string, 0, len(v))
	for _, item := range v {
		if item == nil {
			continue
		}
		id := core.GetID[T](item)
		if !idAssigned[T](id) {
			return fmt.Errorf("delete: a %T without an ID cannot be deleted", *item)
		}
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return fmt.Errorf("delete: no records to delete")
	}
	d.configMu.RLock()
	defer d.configMu.RUnlock()
	toDelete := make(map[string]struct{}, len(ids))
	for _, id := range ids {
		toDelete[id] = struct{}{}
	}

	// Only rows visible through the scope are removed; a row outside it with
	// the same ID stays. Deleting from the highest index keeps the rest valid.
	var indices []int
	for index := range d.scoped() {
		item := d.store.Get(index)
		if item == nil {
			continue
		}
		if _, found := toDelete[core.GetID[T](item)]; found {
			indices = append(indices, index)
		}
	}
	sort.Sort(sort.Reverse(sort.IntSlice(indices)))
	for _, index := range indices {
		d.store.Delete(index)
	}

	return nil
}

// number gives item, which has no ID, the next free one. Call it with the
// write lock held.
func (d *SliceDriver[T]) number(item *T) error {
	if err := core.SetID[T](item, strconv.FormatUint(uint64(*d.nextID), 10)); err != nil {
		return fmt.Errorf("slicedriver: a new %T has no ID, and the driver only gives out numbers; fill it in before the record is saved: %w", *item, err)
	}
	*d.nextID++
	return nil
}

// idAssigned reports whether id identifies a record. An ID field with its
// type's zero value is not assigned yet, as in GORM: 0, or a uuid.UUID of
// zeros.
func idAssigned[T core.Model](id string) bool {
	return id != "" && id != core.ZeroID[T]()
}

// safeFieldByIndex walks the field index without panicking on a nil pointer or
// interface along the path (e.g. a relationship field left nil). It returns
// false when traversal is impossible or the field itself is nil, in which case
// the caller treats the value as empty.
func safeFieldByIndex(v reflect.Value, index []int) (reflect.Value, bool) {
	for _, i := range index {
		for v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface {
			if v.IsNil() {
				return reflect.Value{}, false
			}
			v = v.Elem()
		}
		if v.Kind() != reflect.Struct {
			return reflect.Value{}, false
		}
		v = v.Field(i)
	}
	// Resolve the field itself so *int / any columns filter, search, and sort
	// by value rather than by pointer address. Struct pointers are kept so a
	// pointer-receiver String method still formats them.
	for v.Kind() == reflect.Pointer || v.Kind() == reflect.Interface {
		if v.IsNil() {
			return reflect.Value{}, false
		}
		if v.Kind() == reflect.Pointer && v.Type().Elem().Kind() == reflect.Struct {
			break
		}
		v = v.Elem()
	}
	return storedValue(v)
}

// storedValue replaces a field that implements driver.Valuer (sql.NullString,
// a UUID, an enum stored as text) with the value it stores, as a database
// holds it: the GORM driver filters, searches and sorts that, and printing
// the Go value would give "{x true}". A NULL is no value.
func storedValue(v reflect.Value) (reflect.Value, bool) {
	if !v.CanInterface() {
		return v, true
	}
	valuer, ok := v.Interface().(sqldriver.Valuer)
	if !ok {
		return v, true
	}
	if v.Kind() == reflect.Pointer && v.IsNil() {
		return reflect.Value{}, false
	}
	stored, err := valuer.Value()
	if err != nil || stored == nil {
		return reflect.Value{}, false
	}
	if bytes, isBytes := stored.([]byte); isBytes {
		stored = string(bytes)
	}
	return reflect.ValueOf(stored), true
}

// rowValue returns the model a row holds, as a reflect.Value of its type.
func rowValue(item any) reflect.Value {
	value := reflect.ValueOf(item).Elem()
	if value.Kind() == reflect.Pointer {
		value = value.Elem()
	}
	return value
}

func applyFilters(indices []int, row func(i int) any, request driver.Query, fieldMap map[string]fieldCache, queries customQueries) []int {
	if len(request.Filters) == 0 {
		return indices
	}

	n := 0
	for _, idx := range indices {
		item := row(idx)
		if item == nil {
			continue
		}

		matchesAll := true

		for _, filter := range request.Filters {
			if len(filter.Values) == 0 {
				continue
			}
			if custom := queries.filters[filter.Name]; custom != nil && !filter.Exact {
				if !custom(item, filter) {
					matchesAll = false
					break
				}
				continue
			}

			// checkDefaultFilters has made sure the field exists.
			field, valid := safeFieldByIndex(rowValue(item), fieldMap[filter.Name].index)
			if !valid || !equalsAnyValue(field, filter.Values) {
				matchesAll = false
				break
			}
		}

		if matchesAll {
			indices[n] = idx
			n++
		}
	}
	return indices[:n]
}

// CheckFilter reports whether the driver can apply a filter by this name: one
// registered with WithFilter, or a readable field of the model that isn't a
// time (see driver.IFilterChecker).
func (d *SliceDriver[T]) CheckFilter(name string) error {
	probe := []driver.Filter{{Name: name, Values: []string{""}}}
	modelType := reflect.TypeFor[T]()
	return checkDefaultFilters(probe, getFieldIndices(modelType, []string{name}), d.queries, modelType)
}

// row returns the model at index i as any holding its *T, or nil for a nil
// entry of a pointer slice.
func (d *SliceDriver[T]) row(i int) any {
	if item := d.store.Get(i); item != nil {
		return item
	}
	return nil
}

// checkDefaultFilters refuses a default filter (one without a custom query)
// on a field it can't compare: a name that is no readable field of the model,
// or a time, whose filter sends the date picker's text.
func checkDefaultFilters(filters []driver.Filter, fieldMap map[string]fieldCache, queries customQueries, modelType reflect.Type) error {
	for _, filter := range filters {
		if len(filter.Values) == 0 || queries.filters[filter.Name] != nil && !filter.Exact {
			continue
		}
		info := fieldMap[filter.Name]
		if !info.valid {
			return fmt.Errorf("slicedriver: filter %q names no exported field of %s; register a custom filter with WithFilter", filter.Name, modelType)
		}
		if isTimeType(info.typ) {
			return fmt.Errorf("slicedriver: filter %q is on a time field, which the default filter can't compare; register a custom filter with WithFilter", filter.Name)
		}
	}
	return nil
}

var (
	timeType     = reflect.TypeFor[time.Time]()
	nullTimeType = reflect.TypeFor[sql.NullTime]()
)

// isTimeType reports whether a field holds a time: time.Time, sql.NullTime or
// a type defined on them (gorm.DeletedAt), or a pointer to one.
func isTimeType(typ reflect.Type) bool {
	if typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}
	return typ.ConvertibleTo(timeType) || typ.ConvertibleTo(nullTimeType)
}

// equalsAnyValue reports whether the field equals one of the filter values,
// compared in the field's type: text exactly, numbers by value, booleans by
// their strconv.ParseBool forms. A value that doesn't fit the type matches
// nothing.
func equalsAnyValue(field reflect.Value, values []string) bool {
	for _, value := range values {
		switch field.Kind() {
		case reflect.String:
			if field.String() == value {
				return true
			}
		case reflect.Bool:
			if b, err := strconv.ParseBool(value); err == nil && b == field.Bool() {
				return true
			}
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			if n, err := strconv.ParseInt(value, 10, 64); err == nil && n == field.Int() {
				return true
			}
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64, reflect.Uintptr:
			if n, err := strconv.ParseUint(value, 10, 64); err == nil && n == field.Uint() {
				return true
			}
		case reflect.Float32, reflect.Float64:
			if f, err := strconv.ParseFloat(value, field.Type().Bits()); err == nil && !math.IsNaN(f) && !math.IsInf(f, 0) && f == field.Float() {
				return true
			}
		default:
			if tools.FastToString(field) == value {
				return true
			}
		}
	}
	return false
}

func applySorting(indices []int, row func(i int) any, request driver.Query, fieldMap map[string]fieldCache, queries customQueries) {
	if len(request.Sorts) == 0 {
		return
	}

	type sortSpec struct {
		data     driver.Sort
		field    fieldCache
		hasField bool
		custom   func(a, b any, sort driver.Sort) bool
	}

	specs := make([]sortSpec, 0, len(request.Sorts))
	for _, sortData := range request.Sorts {
		if sortData.Direction != driver.Ascending && sortData.Direction != driver.Descending {
			continue
		}
		spec := sortSpec{data: sortData}
		spec.field, spec.hasField = fieldMap[sortData.Field]
		spec.custom = queries.sorts[sortData.Field]
		specs = append(specs, spec)
	}
	if len(specs) == 0 {
		return
	}

	sort.SliceStable(indices, func(i, j int) bool {
		itemA := row(indices[i])
		itemB := row(indices[j])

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
				before := spec.custom(itemA, itemB, spec.data)
				after := spec.custom(itemB, itemA, spec.data)
				if before != after {
					return before
				}
				continue
			}
			if !spec.hasField || !spec.field.valid {
				continue
			}

			valA, validA := safeFieldByIndex(rowValue(itemA), spec.field.index)
			valB, validB := safeFieldByIndex(rowValue(itemB), spec.field.index)
			if !validA {
				valA = reflect.ValueOf("")
			}
			if !validB {
				valB = reflect.ValueOf("")
			}
			cmp := compareReflectValues(valA, valB)
			if cmp == 0 {
				continue
			}
			if spec.data.Direction == driver.Ascending {
				return cmp < 0
			}
			return cmp > 0
		}

		// Every requested ordering ends in the model ID so equal values remain
		// stable across refreshes and page boundaries.
		cmp := compareIDStrings(core.GetIDOf(itemA), core.GetIDOf(itemB))
		if specs[len(specs)-1].data.Direction == driver.Descending {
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
	// Mixed kinds happen when one side is missing (a nil pointer on the path
	// is compared as ""); typed accessors would panic, so compare as strings.
	kind := a.Kind()
	if kind != b.Kind() {
		kind = reflect.String
	}
	switch kind {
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

func applySearch(indices []int, row func(i int) any, request driver.Query, fieldMap map[string]fieldCache, queries customQueries) []int {
	if request.Search.Value == "" || len(request.Search.Fields) == 0 {
		return indices
	}

	searchTerm := request.Search.Value
	lowerSearchTerm := strings.ToLower(searchTerm)

	n := 0
	for _, idx := range indices {
		item := row(idx)
		if item == nil {
			continue
		}

		var itemValue reflect.Value
		itemValueInitialized := false

		matches := false

		for _, field := range request.Search.Fields {
			if custom := queries.searches[field]; custom != nil {
				if custom(item, driver.Search{Value: searchTerm, Fields: []string{field}}) {
					matches = true
					break
				}
				continue
			}

			if !itemValueInitialized {
				itemValue = rowValue(item)
				itemValueInitialized = true
			}

			if fieldInfo, ok := fieldMap[field]; ok && fieldInfo.valid {
				field, valid := safeFieldByIndex(itemValue, fieldInfo.index)
				if !valid {
					continue
				}
				valStr := strings.ToLower(tools.FastToString(field))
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

func applyPagination(indices []int, offset, limit int) []int {
	total := len(indices)
	offset = max(offset, 0)
	limit = max(limit, 1)

	if offset >= total {
		return []int{}
	}

	end := total
	if limit < total-offset {
		end = offset + limit
	}

	return indices[offset:end]
}
