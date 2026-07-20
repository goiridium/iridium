package gormdriver

import (
	"fmt"
	"reflect"
	"regexp"
	"strings"

	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/context/ctxTable"
	"github.com/iridiumgo/iridium/core/form"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/logger"
)

// GormGlobalQuery is the signature for a global pre-query hook that
// runs once per ListQuery before any column-level filter / sort /
// search.  Use it to fold in soft-delete clauses, multi-tenant
// scoping, default ordering, etc.  Mutate the *gorm.DB in place.
type GormGlobalQuery[T core.Model] = func(query *gorm.DB)

// GormFilterQuery is the signature end users supply to a TextFilter /
// SelectFilter / TabFilter etc. when the table is backed by a
// GORM driver. Push WHERE clauses onto the query using ctx.Get() or ctx.GetAll().
// (the user-supplied filter value).
type GormFilterQuery[T core.Model] = func(query *gorm.DB, ctx *ctxTable.FilterQuery)

// GormSortQuery is the signature for a column's .SortQueryUsing(...)
// callback under GORM.  Push an ORDER BY onto the query branching on
// ctx.Asc() / ctx.Desc().  See DefaultSortQuery for the boilerplate
// implementation that handles plain columns safely.
type GormSortQuery[T core.Model] = func(query *gorm.DB, ctx *ctxDriver.ColumnSortQueryContext)

// GormSearchQuery is the signature for a column's .SearchQueryUsing(...)
// callback under GORM.  Push a LIKE / FTS / etc. clause onto the query
// using ctx.Value (the search term).  See DefaultSearchQuery for the
// safe LIKE-based default.
type GormSearchQuery[T core.Model] = func(query *gorm.DB, ctx *ctxDriver.ColumnSearchQueryContext)

// columnNamePattern defines the set of characters allowed in a column identifier
// before it is concatenated into a raw SQL fragment. Anything that does not
// match is rejected to prevent SQL injection from a developer-supplied key.
var columnNamePattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_.]*$`)

// isSafeColumnIdentifier reports whether name is safe to embed directly in a
// SQL fragment (e.g. ORDER BY x, WHERE x LIKE ?). Dotted table.column names
// are allowed; anything containing whitespace, quotes, semicolons, or other
// metacharacters is rejected.
func isSafeColumnIdentifier(name string) bool {
	return columnNamePattern.MatchString(name)
}

var DefaultSearchQuery = func(query *gorm.DB, ctx *ctxDriver.ColumnSearchQueryContext) {
	if !isSafeColumnIdentifier(ctx.Name) {
		logger.Error("gormdriver: rejected unsafe column name in DefaultSearchQuery: %q", ctx.Name)
		return
	}
	query.Or(query.Where(ctx.Name+" LIKE ?", "%"+ctx.Value+"%"))
}
var DefaultSortQuery = func(query *gorm.DB, ctx *ctxDriver.ColumnSortQueryContext) {
	if !isSafeColumnIdentifier(ctx.Name) {
		logger.Error("gormdriver: rejected unsafe column name in DefaultSortQuery: %q", ctx.Name)
		return
	}
	query.Order(ctx.Name + " " + ctx.Value.String())
}

func (d *GormDriver[T]) GlobalQuery(fn GormGlobalQuery[T]) *GormDriver[T] {
	d.globalQueryFn = fn
	return d
}

func (d *GormDriver[T]) ListQuery(columns []driver.IDriverColumn[T], filters []driver.IDriverFilter[T], ctx *ctxDriver.Column) (*driver.ListQueryResult[T], error) {
	rawColumns, _ := d.getRawColumns(columns)

	// QueryFn the database
	perPage := ctx.TableRequest.PerPage
	queryBuilderResult, err := d.QueryBuilder(columns, filters, ctx)
	if err != nil {
		return nil, err
	}

	// Prepare the final result structure
	queryResult := &driver.ListQueryResult[T]{
		Columns:         rawColumns,
		Rows:            make([]driver.ListQueryResultRow[T], 0),
		Count:           queryBuilderResult.Count,
		Page:            int64(ctx.TableRequest.Page),
		Limit:           perPage,
		CursorPaginated: ctx.CursorPagination,
		StartCursor:     queryBuilderResult.StartCursor,
		HasNextPage:     queryBuilderResult.HasNextPage,
		HasPreviousPage: queryBuilderResult.HasPreviousPage,
	}

	// Use reflection to iterate through the results
	for modelIndex, model := range queryBuilderResult.Models {
		values, err := form.ParseTypeToValues[T](&model)
		if err != nil {
			return nil, err
		}
		var rowData []string
		for _, x := range columns {
			val, ok := values[x.GetKey()]
			// Check for column data from actual model, otherwise set to ""
			cellValue := ""
			if ok && len(val) > 0 {
				cellValue = val[0]
			}
			// Apply any state callbacks attached to this column's cell
			stateCallback := x.GetStateCallback()
			if stateCallback != nil {
				cellValue = stateCallback(cellValue, &ctxDriver.TableCell[T]{
					Column: ctx,
					Model:  &model,
					Value:  cellValue,
				})
			}
			rowData = append(rowData, cellValue)
		}

		rowCursor := ""
		if modelIndex < len(queryBuilderResult.Cursors) {
			rowCursor = queryBuilderResult.Cursors[modelIndex]
		}
		queryResult.Rows = append(queryResult.Rows, driver.ListQueryResultRow[T]{
			ID:     core.GetID[T](&model),
			Data:   rowData,
			Model:  model,
			Cursor: rowCursor,
		})
	}

	return queryResult, nil
}

func (d *GormDriver[T]) ListCursorQuery(columns []driver.IDriverColumn[T], filters []driver.IDriverFilter[T], ctx *ctxDriver.Column) (*driver.ListQueryResult[T], error) {
	cursorCtx := *ctx
	cursorCtx.CursorPagination = true
	return d.ListQuery(columns, filters, &cursorCtx)
}

func (d *GormDriver[T]) FindByID(id string, relations ...string) (*T, error) {
	var result T
	query := d.db.Model(&result)
	if d.globalQueryFn != nil {
		d.globalQueryFn(query)
	}

	if len(relations) > 0 {
		for _, rel := range relations {
			// Check if the developer already handled this in GlobalQuery
			_, isPreloaded := query.Statement.Preloads[rel]
			var isJoined bool
			for _, i := range query.Statement.Joins {
				if i.Name == rel {
					isJoined = true
					break
				}
			}

			// Only auto-preload if it's not already there
			if !isPreloaded && !isJoined && rel != "" {
				query = query.Preload(rel)
			}
		}
	}

	tableName := d.db.NamingStrategy.TableName(reflect.TypeOf(result).Name())
	err := query.Where(fmt.Sprintf("%s.id = ?", tableName), id).First(&result).Error
	if err != nil {
		return nil, err
	}
	return &result, nil
}

func (d *GormDriver[T]) Create(v ...*T) ([]*T, error) {
	var zero T
	query := d.db.Model(&zero)
	if d.globalQueryFn != nil {
		d.globalQueryFn(query)
	}
	err := query.Create(v).Error
	if err != nil {
		return nil, err
	}
	if d.AfterSaveCallback != nil {
		for _, item := range v {
			if item != nil {
				d.AfterSaveCallback(item)
			}
		}
	}
	return v, nil
}

func (d *GormDriver[T]) Update(v ...*T) ([]*T, error) {
	var zeroForTable T
	tableName := d.db.NamingStrategy.TableName(reflect.TypeOf(zeroForTable).Name())
	idFieldName := core.GetIDFieldName[T]()

	for _, item := range v {
		id := core.GetID(item)

		var zero T // fresh zero each iteration so GORM cannot pollute the model pointer
		query := d.db.Model(&zero)
		if d.globalQueryFn != nil {
			d.globalQueryFn(query)
		}

		// Zero the PK on a shallow copy before passing to Updates. GORM emits
		// any non-zero PK in the struct as an additional AND clause; for string
		// PKs this is emitted unquoted (raw SQL identifier), which causes a
		// syntax error in SQLite. The explicit Where clause below is the
		// authoritative row selector, so the PK on the copy is not needed.
		cpy := *item
		if idFieldName != "" {
			if f := reflect.ValueOf(&cpy).Elem().FieldByName(idFieldName); f.IsValid() && f.CanSet() {
				f.SetZero()
			}
		}

		result := query.Where(fmt.Sprintf("%s.id = ?", tableName), id).Updates(&cpy)
		if result.Error != nil {
			return nil, result.Error
		}

		// Reload the record using a parameterised WHERE so that both uint and
		// string primary keys are handled safely (db.First(item, rawString)
		// treats the string as raw SQL, which breaks for non-numeric slugs).
		if err := d.db.Where(fmt.Sprintf("%s.id = ?", tableName), id).First(item).Error; err != nil {
			return nil, err
		}
	}

	return v, nil
}

func (d *GormDriver[T]) Upsert(v ...*T) ([]*T, error) {
	var zeroForTable T
	tableName := d.db.NamingStrategy.TableName(reflect.TypeOf(zeroForTable).Name())

	var zero T
	query := d.db.Model(&zero)
	if d.globalQueryFn != nil {
		d.globalQueryFn(query)
	}

	err := query.Clauses(clause.OnConflict{UpdateAll: true}).Create(v).Error
	if err != nil {
		return nil, err
	}

	for _, item := range v {
		// Use a parameterised WHERE clause so that string PKs (e.g. slugs)
		// are safely quoted rather than emitted as raw SQL identifiers.
		if err := d.db.Where(fmt.Sprintf("%s.id = ?", tableName), core.GetID(item)).First(item).Error; err != nil {
			return nil, err
		}
	}

	return v, nil
}

func (d *GormDriver[T]) Delete(v ...*T) error {
	var zero T
	query := d.db.Model(&zero)
	if d.globalQueryFn != nil {
		d.globalQueryFn(query)
	}
	// GORM handles slice delete natively
	return query.Delete(v).Error
}
func (d *GormDriver[T]) GetName() string {
	return d.name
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

type QueryResult[T core.Model] struct {
	Models          []T
	Cursors         []string
	Count           int64
	StartCursor     string
	HasNextPage     bool
	HasPreviousPage bool
}

func (d *GormDriver[T]) GetRelationships(columns []string) collections.Set[string] {
	relations := collections.SetOf[string]()
	for _, c := range columns {
		if strings.Contains(c, ".") {
			first := strings.Split(c, ".")[0]

			// Strip array index: Car[0] → Car
			if i := strings.Index(first, "["); i != -1 {
				first = first[:i]
			}
			relations.Add(first)
		}
	}
	return relations
}

func (d *GormDriver[T]) QueryBuilder(columns []driver.IDriverColumn[T], filterMap []driver.IDriverFilter[T], ctx *ctxDriver.Column) (*QueryResult[T], error) {
	requestData := ctx.TableRequest
	var zero T

	// Base query will be used for data fetching and counting.
	query := d.db.Model(&zero)

	columnKeys := make([]string, len(columns))
	for i, col := range columns {
		columnKeys[i] = col.GetKey()
	}

	if d.globalQueryFn != nil {
		d.globalQueryFn(query)
	}

	// Preload relationships. First, collect relationship names from columns
	// that carry an explicit Relationship. Then fall back to the legacy
	// dot-sniffing heuristic for columns that do not yet carry relationship
	// metadata (backward compatible).
	relations := d.GetRelationships(columnKeys)

	for _, col := range columns {
		if relName := col.GetRelationshipName(); relName != "" {
			relations.Add(relName)
		}
	}

	for _, rel := range relations.ToSlice() {
		// Check if the developer already handled this in GlobalQuery
		_, isPreloaded := query.Statement.Preloads[rel]
		var isJoined bool
		for _, i := range query.Statement.Joins {
			if i.Name == rel {
				isJoined = true
				break
			}
		}

		// Only auto-preload if it's not already there
		if !isPreloaded && !isJoined {
			query = query.Preload(rel)
		}
	}

	// TODO - this could possible be done from the start rather than here.
	fMap := make(map[string]driver.IDriverFilter[T], len(filterMap))
	for _, f := range filterMap {
		fMap[f.GetKey()] = f
	}

	colMap := make(map[string]driver.IDriverColumn[T], len(columns))
	for _, c := range columns {
		colMap[c.GetKey()] = c
	}

	// Apply filtering
	for _, filterData := range requestData.Filters {
		if len(filterData.Values) == 0 {
			continue
		}

		f, exists := fMap[filterData.Name]
		if !exists {
			continue
		}
		// If a custom query callback wasn't requested, skip this column
		if f.UsingCustomQueryCallback() == false {
			continue
		}

		filterContext := &ctxTable.FilterQuery{
			Name:   filterData.Name,
			Values: filterData.GetAll(),
		}

		// Apply directly to the single query instance

		fx, ok := f.GetQueryCallback().(GormFilterQuery[T])
		if !ok {
			logger.Assert("You've misconfigured your filter query callback! Your callback must EXACTLY match your definition.")
			continue
		}
		fx(query, filterContext)
	}

	// Apply searching
	if requestData.Search != "" && len(columns) > 0 {
		// Create a standalone group for the OR conditions
		searchGroup := d.db.Model(&zero)
		isFirst := true

		for _, c := range columns {
			if !c.IsSearchable() {
				continue
			}

			searchContext := &ctxDriver.ColumnSearchQueryContext{
				Name:  c.GetKey(),
				Value: requestData.Search,
			}

			var fx GormSearchQuery[T]
			if c.UsingCustomSearchQuery() {
				var ok bool
				fx, ok = c.GetSearchQuery().(GormSearchQuery[T])
				if !ok {
					fx = DefaultSearchQuery
					logger.Assert("You've misconfigured your search query callback! Falling back to default search query implementation. Your callback must EXACTLY match your definition")
				}
			} else {
				fx = DefaultSearchQuery
			}

			// Build an or chain
			if isFirst {
				fx(searchGroup, searchContext)
				isFirst = false
			} else {
				// We need a fresh DB instance for the .Or() to avoid pollution
				tempQuery := d.db.Model(&zero)
				fx(tempQuery, searchContext)
				searchGroup = searchGroup.Or(tempQuery)
			}
		}
		// Merge the Search Group into the main query
		if !isFirst {
			query.Where(searchGroup)
		}
	}

	if ctx.CursorPagination {
		var totalCount int64
		if err := query.Count(&totalCount).Error; err != nil {
			return nil, err
		}
		return d.queryCursorPage(query, columns, ctx, totalCount)
	}

	// Apply sorting
	idColumn := d.primaryKeyColumn()
	idSorted := false
	idDescending := false
	for _, sortData := range requestData.Sort {
		if sortData.Direction == enum.SORTNONE {
			continue
		}

		sortCol, exists := colMap[sortData.Column]
		if !exists {
			continue
		}

		sortContext := &ctxDriver.ColumnSortQueryContext{
			Name:  sortData.Column,
			Value: sortData.Direction,
		}

		var fx GormSortQuery[T]
		if sortCol.UsingCustomSortQuery() {
			var ok bool
			fx, ok = sortCol.GetSortQuery().(GormSortQuery[T])
			if !ok {
				logger.Assert("You've misconfigured your sort query callback! Falling back to default sort query implementation. Your callback must EXACTLY match your definition")
				fx = DefaultSortQuery
			}
		} else {
			fx = DefaultSortQuery
		}
		fx(query, sortContext)
		idDescending = sortData.Direction == enum.SORTDESCENDING
		if strings.EqualFold(sortData.Column, idColumn) || strings.EqualFold(sortData.Column, core.GetIDFieldName[T]()) {
			idSorted = true
		}
	}
	if !idSorted {
		query.Order(clause.OrderByColumn{
			Column: clause.Column{Name: idColumn},
			Desc:   idDescending,
		})
	}

	// get the count
	var totalCount int64
	if err := query.Count(&totalCount).Error; err != nil {
		return nil, err
	}

	// get the actual data
	models := make([]T, 0)
	offset, limit := ctx.PaginationBounds()

	err := query.Offset(offset).Limit(limit).Find(&models).Error
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %w", err)
	}

	return &QueryResult[T]{
		Models: models,
		Count:  totalCount,
	}, nil
}

func (d *GormDriver[T]) primaryKeyColumn() string {
	var zero T
	statement := &gorm.Statement{DB: d.db}
	if err := statement.Parse(&zero); err == nil && statement.Schema != nil && statement.Schema.PrioritizedPrimaryField != nil {
		return statement.Schema.PrioritizedPrimaryField.DBName
	}
	return "id"
}

func (d *GormDriver[T]) getNestedFieldValue(modelValue reflect.Value, colName string) reflect.Value {
	parts := strings.Split(colName, ".")
	current := modelValue

	for _, part := range parts {
		if current.Kind() == reflect.Pointer {
			if current.IsNil() {
				return reflect.Value{}
			}
			current = current.Elem()
		}

		if current.Kind() != reflect.Struct {
			return reflect.Value{}
		}

		current = current.FieldByName(part)
		if !current.IsValid() {
			return reflect.Value{}
		}
	}
	return current
}

func (d *GormDriver[T]) GetDBFields() map[string]bool {
	var zero T
	t := reflect.TypeOf(zero)
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}

	fields := map[string]bool{}
	for field := range t.Fields() {

		// Skip ignored fields
		if field.PkgPath != "" { // unexported
			continue
		}

		tag := field.Tag.Get("gorm")
		name := field.Name // default to field name

		// If custom column name is set
		if strings.Contains(tag, "column:") {
			parts := strings.SplitSeq(tag, ";")
			for part := range parts {
				if after, ok := strings.CutPrefix(part, "column:"); ok {
					name = after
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
