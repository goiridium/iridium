package gormdriver

import (
	"context"
	"database/sql"
	sqldriver "database/sql/driver"
	"errors"
	"fmt"
	"math"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
	"uuid"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/schema"

	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/driver"
)

// GormGlobalQuery applies source-wide constraints before a query is executed.
type GormGlobalQuery = func(query *gorm.DB) *gorm.DB

type GormFilterQuery = func(query *gorm.DB, filter driver.Filter) *gorm.DB
type GormSortQuery = func(query *gorm.DB, sort driver.Sort) *gorm.DB
type GormSearchQuery = func(query *gorm.DB, search driver.Search) *gorm.DB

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

// DefaultSearchQuery matches the rows whose search field contains the search
// value, ignoring case, with no character of it read as a LIKE wildcard. The
// field is resolved to its column as in fieldColumn; a column that doesn't
// hold text is compared as text. Case folding is the database's: SQLite's
// LOWER folds only ASCII letters.
func DefaultSearchQuery(query *gorm.DB, search driver.Search) *gorm.DB {
	column, field, err := schemaColumn(query, search.Field(), "search")
	if err != nil {
		_ = query.AddError(err)
		return query
	}
	target := "?"
	if !holdsText(field) {
		target = "CAST(? AS " + textType(query) + ")"
	}
	return query.Where("LOWER("+target+") LIKE LOWER(?) ESCAPE '"+likeEscape+"'", column, "%"+escapeLike(search.Value)+"%")
}

// likeEscape escapes the default search's LIKE pattern. It isn't a backslash,
// which MySQL reads as an escape inside the string literal itself.
const likeEscape = "!"

var likeEscaper = strings.NewReplacer(likeEscape, likeEscape+likeEscape, "%", likeEscape+"%", "_", likeEscape+"_")

// escapeLike makes value match only itself in a LIKE pattern.
func escapeLike(value string) string {
	return likeEscaper.Replace(value)
}

// holdsText reports whether a model field is text in the database, so its
// column needs no cast before LOWER and LIKE: Go text that no type tag makes
// another type of column. A string tagged type:uuid is a uuid column, which
// Postgres has no LOWER for. A column without a model field is cast.
func holdsText(field *schema.Field) bool {
	if field == nil {
		return false
	}
	typ := field.FieldType
	if typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}
	return typ.Kind() == reflect.String && field.DataType == schema.String
}

// textType is the type a column is cast to for the default search, in the
// query's SQL dialect.
func textType(query *gorm.DB) string {
	if query != nil && query.Dialector != nil {
		switch query.Dialector.Name() {
		case "mysql":
			return "CHAR"
		case "sqlserver":
			return "NVARCHAR(MAX)"
		}
	}
	return "TEXT"
}

// DefaultSortQuery orders by the sort field, resolved to its column as in
// fieldColumn.
func DefaultSortQuery(query *gorm.DB, sort driver.Sort) *gorm.DB {
	column, err := fieldColumn(query, sort.Field, "sort")
	if err != nil {
		_ = query.AddError(err)
		return query
	}
	return query.Order(clause.OrderByColumn{Column: column, Desc: sort.Direction == driver.Descending})
}

// fieldColumn resolves the field a default filter, search or sort names: a Go
// field name (CountryCode) or a column name (country_code) of the model becomes
// that column of the model's table. Another plain name is used as a column
// as it is (a column the model has no field for). A path through a relation
// (User.Name) is refused: the query doesn't join relations, so it needs a
// custom query (WithFilter, WithSearch or WithSort). use is "filter",
// "search" or "sort", for the error.
func fieldColumn(query *gorm.DB, field, use string) (clause.Column, error) {
	column, _, err := schemaColumn(query, field, use)
	return column, err
}

// schemaColumn is fieldColumn that also returns the model's field for the
// column, or nil for a column the model has no field for.
func schemaColumn(query *gorm.DB, field, use string) (clause.Column, *schema.Field, error) {
	if !isSafeColumnIdentifier(field) {
		return clause.Column{}, nil, fmt.Errorf("gormdriver: unsafe %s field %q", use, field)
	}
	modelSchema := querySchema(query)
	if modelSchema == nil {
		return clause.Column{Name: field}, nil, nil
	}
	if schemaField := modelSchema.LookUpField(field); schemaField != nil && schemaField.DBName != "" {
		return clause.Column{Table: clause.CurrentTable, Name: schemaField.DBName}, schemaField, nil
	}
	if first, _, dotted := strings.Cut(field, "."); dotted {
		if _, isRelation := modelSchema.Relationships.Relations[first]; isRelation {
			return clause.Column{}, nil, fmt.Errorf("gormdriver: %s field %q is on the relation %q, which the default %s doesn't join; register a custom %s with With%s", use, field, first, use, use, strings.ToUpper(use[:1])+use[1:])
		}
	}
	return clause.Column{Name: field}, nil, nil
}

var (
	timeType     = reflect.TypeFor[time.Time]()
	nullTimeType = reflect.TypeFor[sql.NullTime]()
	valuerType   = reflect.TypeFor[sqldriver.Valuer]()
)

// filterValues converts a default filter's values to the Go type of the
// model's field, so the database compares like with like: a switch filter's
// "true" against a boolean column stored as 1, a number against a number. A
// value that doesn't fit the type is left out, as it can match no row. A time
// field (time.Time, sql.NullTime or a type defined on them, such as
// gorm.DeletedAt) is refused: its filter sends the date picker's text, which
// equality can't answer. Values for a column without a model field, or for a type with
// its own driver.Valuer, stay text for the database to compare.
func filterValues(field *schema.Field, name string, values []string) ([]any, error) {
	out := make([]any, 0, len(values))
	if field == nil {
		for _, value := range values {
			out = append(out, value)
		}
		return out, nil
	}
	typ := field.FieldType
	if typ.Kind() == reflect.Pointer {
		typ = typ.Elem()
	}
	if typ.ConvertibleTo(timeType) || typ.ConvertibleTo(nullTimeType) {
		return nil, fmt.Errorf("gormdriver: filter %q is on a time field, which the default filter can't compare; register a custom filter with WithFilter", name)
	}
	if typ.Implements(valuerType) || reflect.PointerTo(typ).Implements(valuerType) {
		for _, value := range values {
			out = append(out, value)
		}
		return out, nil
	}
	for _, value := range values {
		switch typ.Kind() {
		case reflect.Bool:
			if b, err := strconv.ParseBool(value); err == nil {
				out = append(out, b)
			}
		case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
			if n, err := strconv.ParseInt(value, 10, typ.Bits()); err == nil {
				out = append(out, n)
			}
		case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
			if n, err := strconv.ParseUint(value, 10, typ.Bits()); err == nil {
				out = append(out, n)
			}
		case reflect.Float32, reflect.Float64:
			if f, err := strconv.ParseFloat(value, typ.Bits()); err == nil && !math.IsNaN(f) && !math.IsInf(f, 0) {
				out = append(out, f)
			}
		default:
			out = append(out, value)
		}
	}
	return out, nil
}

// querySchema returns the parsed schema of the query's model, or nil when it
// has none.
func querySchema(query *gorm.DB) *schema.Schema {
	if query == nil || query.Statement == nil {
		return nil
	}
	if query.Statement.Schema == nil && query.Statement.Model != nil {
		_ = query.Statement.Parse(query.Statement.Model)
	}
	return query.Statement.Schema
}

// WithGlobalQuery configures this driver and returns it for fluent chaining.
// Configuration is applied to the receiver even when the returned value is ignored.
func (d *GormDriver[T]) WithGlobalQuery(fn GormGlobalQuery) *GormDriver[T] {
	d.queryMu.Lock()
	d.globalQueryFn = fn
	d.queryMu.Unlock()
	return d
}

// WithAssociations lets a scoped driver's Create and Upsert save the model's
// associations, as GORM does by default, and its Update save the
// relationships driver.WithRelations names. A driver with a global query
// leaves them out: GORM saves associated rows by their own keys, so a scoped
// write could move or overwrite rows outside the scope. Save relations
// through their own scoped drivers, or opt in here when the scope covers them.
func (d *GormDriver[T]) WithAssociations() *GormDriver[T] {
	d.queryMu.Lock()
	d.saveAssociations = true
	d.queryMu.Unlock()
	return d
}

// omitsAssociations reports whether writes leave the model's associations
// out: a scoped driver's do, unless it opted in with WithAssociations.
func (d *GormDriver[T]) omitsAssociations() bool {
	d.queryMu.RLock()
	defer d.queryMu.RUnlock()
	return d.globalQueryFn != nil && !d.saveAssociations
}

// WithFilter configures a named filter on this driver and returns it for fluent chaining.
// It replaces the default filter for that name (see driver.Filter), for example
// for a partial match, a date range or a field through a relation.
func (d *GormDriver[T]) WithFilter(name string, query GormFilterQuery) *GormDriver[T] {
	d.queryMu.Lock()
	d.filterQueries[name] = query
	d.queryMu.Unlock()
	return d
}

// WithSearch configures a named search on this driver and returns it for fluent chaining.
func (d *GormDriver[T]) WithSearch(name string, query GormSearchQuery) *GormDriver[T] {
	d.queryMu.Lock()
	d.searchQueries[name] = query
	d.queryMu.Unlock()
	return d
}

// WithSort configures a named sort on this driver and returns it for fluent chaining.
func (d *GormDriver[T]) WithSort(name string, query GormSortQuery) *GormDriver[T] {
	d.queryMu.Lock()
	d.sortQueries[name] = query
	d.queryMu.Unlock()
	return d
}

// WithAfterSave configures the save callback on this driver and returns it for fluent chaining.
func (d *GormDriver[T]) WithAfterSave(callback func(model *T)) *GormDriver[T] {
	d.queryMu.Lock()
	d.afterSaveCallback = callback
	d.queryMu.Unlock()
	return d
}

// CheckFilter reports whether the driver can apply a filter by this name: one
// registered with WithFilter, or a column that isn't a time nor through a
// relation (see driver.IFilterChecker). A name that is no field of the model
// is taken as a column only the database can vouch for.
func (d *GormDriver[T]) CheckFilter(name string) error {
	d.queryMu.RLock()
	custom := d.filterQueries[name]
	d.queryMu.RUnlock()
	if custom != nil || d.db == nil {
		return nil
	}
	var zero T
	_, field, err := schemaColumn(d.db.Model(&zero), name, "filter")
	if err != nil {
		return err
	}
	_, err = filterValues(field, name, nil)
	return err
}

// CheckColumn returns an error when the model's field name has no column: one
// tagged gorm:"-", or a relation (see driver.IColumnChecker).
func (d *GormDriver[T]) CheckColumn(name string) error {
	if d.db == nil {
		return nil
	}
	var zero T
	return checkColumn(d.db.Model(&zero), name)
}

func checkColumn(query *gorm.DB, name string) error {
	modelSchema := querySchema(query)
	if modelSchema == nil {
		return nil
	}
	if field := modelSchema.LookUpField(name); field == nil || field.DBName == "" {
		return fmt.Errorf("gormdriver: %s has no column for the field %s", modelSchema.Name, name)
	}
	return nil
}

func (d *GormDriver[T]) globalQuery() GormGlobalQuery {
	d.queryMu.RLock()
	defer d.queryMu.RUnlock()
	return d.globalQueryFn
}

// applyScope applies the global query to query, keeping its conditions in
// one group (see applyGrouped).
func (d *GormDriver[T]) applyScope(query *gorm.DB) *gorm.DB {
	globalQuery := d.globalQuery()
	if globalQuery == nil {
		return query
	}
	return applyGrouped(query, globalQuery)
}

// applyGrouped runs fn on query and wraps the WHERE conditions fn added in one
// parenthesised group. GORM keeps every Where and Or of a statement in one
// flat list and joins a lone Or to whatever comes before it, so without the
// group a scope or filter written as Where(a).Or(b) would turn "scope AND
// key" into "a OR (b AND key)" and reach rows outside the scope.
func applyGrouped(query *gorm.DB, fn func(*gorm.DB) *gorm.DB) *gorm.DB {
	from := whereLen(query)
	query = fn(query)
	whereClause, ok := query.Statement.Clauses["WHERE"]
	if !ok {
		return query
	}
	where, ok := whereClause.Expression.(clause.Where)
	if !ok || len(where.Exprs) <= from {
		return query
	}
	added := where.Exprs[from:]
	if len(added) == 1 {
		if _, isOr := added[0].(clause.OrConditions); !isOr {
			return query
		}
	}
	exprs := make([]clause.Expression, 0, from+1)
	exprs = append(exprs, where.Exprs[:from]...)
	exprs = append(exprs, clause.AndConditions{Exprs: append([]clause.Expression(nil), added...)})
	whereClause.Expression = clause.Where{Exprs: exprs}
	query.Statement.Clauses["WHERE"] = whereClause
	return query
}

// whereLen is how many conditions query's WHERE clause holds.
func whereLen(query *gorm.DB) int {
	if whereClause, ok := query.Statement.Clauses["WHERE"]; ok {
		if where, ok := whereClause.Expression.(clause.Where); ok {
			return len(where.Exprs)
		}
	}
	return 0
}

func (d *GormDriver[T]) afterSave() func(model *T) {
	d.queryMu.RLock()
	defer d.queryMu.RUnlock()
	return d.afterSaveCallback
}

func (d *GormDriver[T]) Query(ctx context.Context, request driver.Query) (*driver.Page[T], error) {
	return d.query(ctx, request)
}

func (d *GormDriver[T]) FindByID(ctx context.Context, id string, relations ...string) (*T, error) {
	if err := contextErr(ctx); err != nil {
		return nil, err
	}
	if len(d.idsTheKeyHolds([]string{id})) == 0 {
		return nil, fmt.Errorf("item with ID %q %w: the key can't hold it", id, driver.ErrNotFound)
	}
	var result T
	query := d.scopedQuery(ctx, &result, relations)
	err := query.Where(d.keyIs(id)).First(&result).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, fmt.Errorf("item with ID %s %w: %w", id, driver.ErrNotFound, err)
	}
	if err != nil {
		return nil, err
	}
	return &result, nil
}

// FindByIDs returns the records among ids within the driver's scope, in the
// order of ids, with one query (see driver.IFindByIDs).
func (d *GormDriver[T]) FindByIDs(ctx context.Context, ids []string, relations ...string) ([]*T, error) {
	if err := contextErr(ctx); err != nil {
		return nil, err
	}
	ids = d.idsTheKeyHolds(ids)
	if len(ids) == 0 {
		return []*T{}, nil
	}
	var rows []T
	query := d.scopedQuery(ctx, new(T), relations)
	err := query.Where(d.keyIn(ids)).Find(&rows).Error
	if err != nil {
		return nil, err
	}
	byID := make(map[string]*T, len(rows))
	for i := range rows {
		byID[core.GetID(&rows[i])] = &rows[i]
	}
	result := make([]*T, 0, len(rows))
	for _, id := range ids {
		if row, ok := byID[id]; ok {
			result = append(result, row)
			delete(byID, id)
		}
	}
	return result, nil
}

// LookupDriver is the driver FindByIDs looks records up for (see
// driver.IFindByIDs).
func (d *GormDriver[T]) LookupDriver() driver.IDriver[T] {
	return d
}

// idsTheKeyHolds leaves out the ids the primary key can't hold, such as
// letters for an integer key. No record has such an id, and a database that
// checks the cast would otherwise fail the whole query on one.
func (d *GormDriver[T]) idsTheKeyHolds(ids []string) []string {
	key := d.primaryKeyField()
	if key == nil {
		return ids
	}
	held := make([]string, 0, len(ids))
	for _, id := range ids {
		if keyHolds(d.db, key, id) {
			held = append(held, id)
		}
	}
	return held
}

// keyHolds reports whether the key can be id, going by its Go type and by
// the type its column has. A key of a type GORM doesn't classify holds
// anything, and the database decides.
func keyHolds(db *gorm.DB, key *schema.Field, id string) bool {
	// GORM picks the integer column from the field's size as these bands do.
	bits := 64
	switch {
	case key.Size > 0 && key.Size <= 8:
		bits = 8
	case key.Size > 8 && key.Size <= 16:
		bits = 16
	case key.Size > 16 && key.Size <= 32:
		bits = 32
	}
	// A type tag ("type:bigint") takes the place of the Go type in DataType.
	for _, dataType := range []schema.DataType{key.GORMDataType, key.DataType} {
		var err error
		switch dataType {
		case schema.Int:
			_, err = strconv.ParseInt(id, 10, bits)
		case schema.Uint:
			_, err = strconv.ParseUint(id, 10, bits)
		case schema.Float:
			_, err = strconv.ParseFloat(id, 64)
		case schema.Bool:
			_, err = strconv.ParseBool(id)
		}
		if err != nil {
			return false
		}
	}
	// SQLite keeps any text in a column of any type.
	if db.Name() == "sqlite" {
		return true
	}
	if !utf8.ValidString(id) || strings.ContainsRune(id, 0) {
		return false
	}
	if columnType := db.Migrator().FullDataTypeOf(key).SQL; strings.HasPrefix(strings.ToLower(columnType), "uuid") {
		_, err := uuid.Parse(id)
		return err == nil
	}
	return true
}

// scopedQuery starts a query on model with the driver's global query and the
// relations to preload.
func (d *GormDriver[T]) scopedQuery(ctx context.Context, model *T, relations []string) *gorm.DB {
	query := d.db.WithContext(ctx).Model(model)
	query = d.applyScope(query)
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
			// Forms ask for the first segment of every dotted field and for
			// every repeater; a serialized or embedded field is not a
			// relationship, and GORM refuses to preload one.
			if !isRelationshipPath(querySchema(query), rel) {
				continue
			}
			query = preloadInKeyOrder(query, rel)
		}
	}
	return query
}

// isRelationshipPath reports whether path ("Lines", "Lines.Product") names a
// relationship at every step from s.
func isRelationshipPath(s *schema.Schema, path string) bool {
	for _, name := range strings.Split(path, ".") {
		if s == nil {
			return false
		}
		relationship, ok := s.Relationships.Relations[name]
		if !ok {
			return false
		}
		s = relationship.FieldSchema
	}
	return true
}

// preloadInKeyOrder preloads the relationship at path, a list's rows in the
// order of their primary key. Without an ORDER BY a database returns them as
// it holds them, and Postgres moves a row it rewrites, so a form's repeater
// would list a record's lines in a new order after each save.
func preloadInKeyOrder(query *gorm.DB, path string) *gorm.DB {
	var relationship *schema.Relationship
	s := querySchema(query)
	for name := range strings.SplitSeq(path, ".") {
		if s == nil {
			return query.Preload(path)
		}
		r, ok := s.Relationships.Relations[name]
		if !ok {
			return query.Preload(path)
		}
		relationship, s = r, r.FieldSchema
	}
	if relationship == nil || (relationship.Type != schema.HasMany && relationship.Type != schema.Many2Many) ||
		relationship.FieldSchema == nil || relationship.FieldSchema.PrioritizedPrimaryField == nil {
		return query.Preload(path)
	}
	key := relationship.FieldSchema.PrioritizedPrimaryField.DBName
	return query.Preload(path, func(db *gorm.DB) *gorm.DB {
		return db.Order(clause.OrderByColumn{Column: clause.Column{Table: clause.CurrentTable, Name: key}})
	})
}

// relationshipPrefix returns the relationships a dotted field passes through:
// "Customer.Company" for "Customer.Company.Name", "Lines" for "Lines[0].Note",
// and "" for a field of an embedded or serialized struct ("Address.City"),
// which GORM refuses to preload.
func relationshipPrefix(s *schema.Schema, path string) string {
	var names []string
	for name := range strings.SplitSeq(path, ".") {
		if i := strings.Index(name, "["); i != -1 {
			name = name[:i]
		}
		if s == nil {
			break
		}
		relationship, ok := s.Relationships.Relations[name]
		if !ok {
			break
		}
		names = append(names, name)
		s = relationship.FieldSchema
	}
	return strings.Join(names, ".")
}

// Create inserts the records, and the model's associations with them unless
// the driver has a global query and did not call WithAssociations. It refuses
// a record whose text key is still empty after GORM's hooks, or one with such
// a related row, unless the key has a default.
func (d *GormDriver[T]) Create(ctx context.Context, v ...*T) ([]*T, error) {
	if err := contextErr(ctx); err != nil {
		return nil, err
	}
	var zero T
	model, related := querySchema(d.db.Model(&zero)), !d.omitsAssociations()
	err := createKeyed(d.db.WithContext(ctx), model, rows(reflect.ValueOf(v)), related, func(tx *gorm.DB) error {
		query := tx.Model(&zero)
		if !related {
			query = query.Omit(clause.Associations)
		}
		return d.applyScope(query).Create(v).Error
	})
	if err != nil {
		return nil, err
	}
	if afterSave := d.afterSave(); afterSave != nil {
		for _, item := range v {
			if item != nil {
				afterSave(item)
			}
		}
	}
	return v, nil
}

// createKeyed runs create, which inserts records, structs of the model s, and
// with related set their related rows. GORM fills keys in as it inserts, so a
// record that starts without one goes in within a transaction, and out again
// if its key was left empty (see refuseEmptyKey).
func createKeyed(db *gorm.DB, s *schema.Schema, records []reflect.Value, related bool, create func(tx *gorm.DB) error) error {
	if emptyKey(db.Statement.Context, s, records, related) == nil {
		return create(db)
	}
	return db.Transaction(func(tx *gorm.DB) error {
		return refuseEmptyKey(tx, s, records, related, create(tx))
	})
}

// refuseEmptyKey answers for an insert of records that ended with err. One
// whose text key was still empty took the key "", which only one row can have:
// the next is a duplicate of it, or takes the row from the record it is under.
// It is refused with what its model lacks.
func refuseEmptyKey(tx *gorm.DB, s *schema.Schema, records []reflect.Value, related bool, err error) error {
	if err != nil && !isDuplicate(tx, err) {
		return err
	}
	key := emptyKey(tx.Statement.Context, s, records, related)
	if key == nil {
		return err
	}
	refusal := fmt.Errorf("gormdriver: the new %s's %s is empty: fill it in in a BeforeCreate hook, or give its column a default", key.Schema.Name, key.Name)
	return errors.Join(refusal, err)
}

// emptyKey returns the text key that is empty in one of records, or with
// related set in a row GORM inserts with them. Only the app or its hooks can
// fill such a key in: the database numbers integer keys, and gives a key with
// a default its own.
func emptyKey(ctx context.Context, s *schema.Schema, records []reflect.Value, related bool) *schema.Field {
	// Related records can point back at each other.
	seen := map[any]bool{}
	var find func(s *schema.Schema, records []reflect.Value) *schema.Field
	find = func(s *schema.Schema, records []reflect.Value) *schema.Field {
		if s == nil {
			return nil
		}
		var key *schema.Field
		if len(s.PrimaryFields) == 1 {
			field := s.PrimaryFields[0]
			if !field.HasDefaultValue && (field.GORMDataType == schema.String || field.GORMDataType == schema.Bytes) {
				key = field
			}
		}
		relationships := slices.Concat(s.Relationships.BelongsTo, s.Relationships.HasOne, s.Relationships.HasMany, s.Relationships.Many2Many)
		for _, record := range records {
			if key != nil {
				if _, empty := key.ValueOf(ctx, record); empty {
					return key
				}
			}
			if !related || len(relationships) == 0 || seen[record.Addr().Interface()] {
				continue
			}
			seen[record.Addr().Interface()] = true
			for _, rel := range relationships {
				// GORM leaves out a relationship that holds nothing.
				if _, zero := rel.Field.ValueOf(ctx, record); zero {
					continue
				}
				if found := find(rel.FieldSchema, rows(rel.Field.ReflectValueOf(ctx, record))); found != nil {
					return found
				}
			}
		}
		return nil
	}
	return find(s, records)
}

// isDuplicate reports whether err is the database refusing a key that is taken.
func isDuplicate(db *gorm.DB, err error) bool {
	if translator, ok := db.Dialector.(gorm.ErrorTranslator); ok {
		err = translator.Translate(err)
	}
	return errors.Is(err, gorm.ErrDuplicatedKey)
}

// Update saves each record's columns, within the driver's scope. Given a
// context from driver.WithRelations (an edit form passes the relationships
// its fields read), it also saves the record's edits to those relationships
// (see saveRelationships), unless the driver has a global query and did not
// call WithAssociations. It returns the records as stored, with the named
// relationships loaded. The writes share one transaction.
//
// The model's GORM hooks run on each record as they do for db.Save (see
// updateRecord).
func (d *GormDriver[T]) Update(ctx context.Context, v ...*T) ([]*T, error) {
	if err := contextErr(ctx); err != nil {
		return nil, err
	}
	idFieldName := core.GetIDFieldName[T]()
	relations := driver.RelationsOf(ctx)
	var owned []*schema.Relationship
	if !d.omitsAssociations() {
		var zero T
		owned = ownedRelationships(querySchema(d.db.Model(&zero)), relations)
	}

	err := d.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for _, item := range v {
			if item == nil {
				continue
			}
			id := core.GetID(item)

			var zero, stored T
			if len(owned) > 0 {
				// Read before the write: what the relationships held is what
				// the edits are compared with.
				load := d.applyScope(tx.Model(&zero))
				for _, rel := range owned {
					load = load.Preload(rel.Name)
				}
				if err := load.Where(d.keyIs(id)).Take(&stored).Error; err != nil {
					if errors.Is(err, gorm.ErrRecordNotFound) {
						return fmt.Errorf("update: record with id %s %w in driver scope", id, driver.ErrNotFound)
					}
					return err
				}
			}

			query := d.applyScope(tx.Model(&zero)).Select("*")
			if idFieldName != "" {
				query = query.Omit(idFieldName)
			}
			lookup := d.applyScope(tx.Model(&zero)).Where(d.keyIs(id))
			// The hooks may change the record, so they get a copy.
			record := *item
			if err := updateRecord(tx, query.Where(d.keyIs(id)), lookup, id, reflect.ValueOf(&record).Elem(), reflect.ValueOf(&stored).Elem(), owned); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return nil, err
	}

	ids := make([]string, 0, len(v))
	for _, item := range v {
		if item == nil {
			continue
		}
		ids = append(ids, core.GetID(item))
	}

	var zero T
	reloadQuery := d.scopedQuery(ctx, &zero, relations)
	var reloaded []T
	if err := reloadQuery.Where(d.keyIn(ids)).Find(&reloaded).Error; err != nil {
		return nil, err
	}

	reloadedByID := make(map[string]*T, len(reloaded))
	for i := range reloaded {
		reloadedByID[core.GetID(&reloaded[i])] = &reloaded[i]
	}
	afterSave := d.afterSave()
	for _, item := range v {
		if item == nil {
			continue
		}
		id := core.GetID(item)
		r, ok := reloadedByID[id]
		if !ok {
			return nil, fmt.Errorf("update: record with id %s %w", id, driver.ErrNotFound)
		}
		*item = *r
		if afterSave != nil {
			afterSave(item)
		}
	}

	return v, nil
}

// Upsert inserts the records, or updates every column of those whose key is
// stored already. It refuses an empty text key as Create does: the next record
// without one would be written over it.
func (d *GormDriver[T]) Upsert(ctx context.Context, v ...*T) ([]*T, error) {
	if err := contextErr(ctx); err != nil {
		return nil, err
	}

	var zero T
	globalQuery := d.globalQuery()
	model, records, related := querySchema(d.db.Model(&zero)), rows(reflect.ValueOf(v)), !d.omitsAssociations()
	upsert := func(tx *gorm.DB) error {
		query := tx.Model(&zero)
		if !related {
			query = query.Omit(clause.Associations)
		}
		if globalQuery != nil {
			if err := d.checkUpsertScope(tx, globalQuery, v); err != nil {
				return err
			}
			query = applyGrouped(query, globalQuery)
		}
		return query.Clauses(clause.OnConflict{UpdateAll: true}).Create(v).Error
	}
	var err error
	if globalQuery != nil {
		// The check and the write share a transaction. Under the database's
		// default isolation that narrows, but doesn't close, the window for
		// another transaction to create or move a record with the same key.
		err = d.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
			return refuseEmptyKey(tx, model, records, related, upsert(tx))
		})
	} else {
		err = createKeyed(d.db.WithContext(ctx), model, records, related, upsert)
	}
	if err != nil {
		return nil, err
	}

	ids := make([]string, 0, len(v))
	for _, item := range v {
		if item == nil {
			continue
		}
		ids = append(ids, core.GetID(item))
	}

	var reloadZero T
	reloadQuery := d.db.WithContext(ctx).Model(&reloadZero)
	reloadQuery = d.applyScope(reloadQuery)
	var reloaded []T
	if err := reloadQuery.Where(d.keyIn(ids)).Find(&reloaded).Error; err != nil {
		return nil, err
	}

	reloadedByID := make(map[string]*T, len(reloaded))
	for i := range reloaded {
		reloadedByID[core.GetID(&reloaded[i])] = &reloaded[i]
	}
	afterSave := d.afterSave()
	for _, item := range v {
		if item == nil {
			continue
		}
		if r, ok := reloadedByID[core.GetID(item)]; ok {
			*item = *r
			if afterSave != nil {
				afterSave(item)
			}
		}
	}

	return v, nil
}

// checkUpsertScope refuses to upsert a model whose key belongs to a record
// outside the global query's scope. INSERT ... ON CONFLICT DO UPDATE takes no
// WHERE, so the scope would not stop it, and a driver scoped to one tenant
// would overwrite another tenant's record with the same key. Soft-deleted
// records still hold their keys, so both lookups include them. A model
// without a single primary key can't be checked, so it is refused.
func (d *GormDriver[T]) checkUpsertScope(tx *gorm.DB, globalQuery GormGlobalQuery, v []*T) error {
	var zero T
	statement := &gorm.Statement{DB: tx}
	if err := statement.Parse(&zero); err != nil {
		return err
	}
	// GORM prioritises a field named ID within a composite key, so a check by
	// that column alone would let a row of another scope with the same ID be
	// overwritten.
	primaryKey := statement.Schema.PrioritizedPrimaryField
	if primaryKey == nil || len(statement.Schema.PrimaryFields) != 1 {
		return fmt.Errorf("gormdriver: Upsert on a driver with a global query needs a single primary key, and %T has %d", zero, len(statement.Schema.PrimaryFields))
	}
	keys := make([]any, 0, len(v))
	for _, item := range v {
		if item == nil {
			continue
		}
		if key, isZero := primaryKey.ValueOf(tx.Statement.Context, reflect.ValueOf(item).Elem()); !isZero {
			keys = append(keys, key)
		}
	}
	if len(keys) == 0 {
		return nil
	}
	byKey := clause.IN{Column: clause.Column{Table: clause.CurrentTable, Name: primaryKey.DBName}, Values: keys}
	var existing, visible []string
	if err := tx.Unscoped().Model(&zero).Where(byKey).Pluck(primaryKey.DBName, &existing).Error; err != nil {
		return err
	}
	if err := applyGrouped(tx.Unscoped().Model(&zero), globalQuery).Where(byKey).Pluck(primaryKey.DBName, &visible).Error; err != nil {
		return err
	}
	inScope := make(map[string]struct{}, len(visible))
	for _, key := range visible {
		inScope[key] = struct{}{}
	}
	for _, key := range existing {
		if _, ok := inScope[key]; !ok {
			return fmt.Errorf("upsert: record with id %s %w in driver scope", key, driver.ErrNotFound)
		}
	}
	return nil
}

// Delete deletes the records, within the driver's scope. The model's
// BeforeDelete and AfterDelete hooks run on each of them, in one transaction
// with the delete.
func (d *GormDriver[T]) Delete(ctx context.Context, v ...*T) error {
	if err := contextErr(ctx); err != nil {
		return err
	}
	var zero T
	statement := &gorm.Statement{DB: d.db}
	if err := statement.Parse(&zero); err != nil {
		return err
	}
	primaryKey := statement.Schema.PrioritizedPrimaryField
	if primaryKey == nil {
		return fmt.Errorf("delete: %T has no primary key", zero)
	}
	// The key condition is built here rather than left to GORM, which drops it
	// for a model whose key is zero. With a global query the scope's WHERE
	// would then be the only condition, and every row in the scope would go.
	keys := make([]any, 0, len(v))
	records := make([]*T, 0, len(v))
	for _, item := range v {
		if item == nil {
			continue
		}
		key, isZero := primaryKey.ValueOf(ctx, reflect.ValueOf(item).Elem())
		if isZero {
			return fmt.Errorf("delete: a %T without a primary key cannot be deleted", zero)
		}
		keys = append(keys, key)
		records = append(records, item)
	}
	if len(keys) == 0 {
		return errors.New("delete: no records to delete")
	}

	remove := func(tx *gorm.DB) error {
		return deleteRecords(d.applyScope(tx.Model(&zero)).Where(clause.IN{
			Column: clause.Column{Table: clause.CurrentTable, Name: primaryKey.DBName},
			Values: keys,
		}), records, &zero)
	}
	if hasDeleteHooks(statement.Schema) {
		// What a hook writes goes with the delete, or not at all.
		return d.db.WithContext(ctx).Transaction(remove)
	}
	return remove(d.db.WithContext(ctx))
}

func contextErr(ctx context.Context) error {
	if ctx == nil {
		return fmt.Errorf("context is nil")
	}
	return ctx.Err()
}

func (d *GormDriver[T]) query(ctx context.Context, request driver.Query) (*driver.Page[T], error) {
	if err := contextErr(ctx); err != nil {
		return nil, err
	}
	var zero T
	query := d.db.WithContext(ctx).Model(&zero)

	query = d.applyScope(query)

	relations := make(map[string]struct{})
	for _, field := range request.Fields {
		relationship := field.Relationship
		if relationship == "" && strings.Contains(field.Name, ".") {
			relationship = relationshipPrefix(querySchema(query), field.Name)
		}
		if relationship != "" {
			relations[relationship] = struct{}{}
		}
	}

	for rel := range relations {
		_, isPreloaded := query.Statement.Preloads[rel]
		// A path through a relationship the global query joins is left to the
		// join: preloading it would load the joined one a second time.
		first, _, _ := strings.Cut(rel, ".")
		var isJoined bool
		for _, i := range query.Statement.Joins {
			if i.Name == rel || i.Name == first {
				isJoined = true
				break
			}
		}

		if !isPreloaded && !isJoined {
			query = preloadInKeyOrder(query, rel)
		}
	}

	d.queryMu.RLock()
	filterQueries := cloneQueryMap(d.filterQueries)
	searchQueries := cloneQueryMap(d.searchQueries)
	sortQueries := cloneQueryMap(d.sortQueries)
	d.queryMu.RUnlock()

	for _, filter := range request.Filters {
		if len(filter.Values) == 0 {
			continue
		}
		if custom := filterQueries[filter.Name]; custom != nil && !filter.Exact {
			query = applyGrouped(query, func(q *gorm.DB) *gorm.DB { return custom(q, filter) })
			continue
		}
		column, field, err := schemaColumn(query, filter.Name, "filter")
		if err != nil {
			return nil, err
		}
		values, err := filterValues(field, filter.Name, filter.Values)
		if err != nil {
			return nil, err
		}
		// No values left builds IN (NULL), which matches no row.
		query = query.Where(clause.IN{Column: column, Values: values})
	}

	if request.Search.Value != "" && len(request.Search.Fields) > 0 {
		searchGroup := d.db.Model(&zero)
		isFirst := true
		for _, field := range request.Search.Fields {
			search := driver.Search{Value: request.Search.Value, Fields: []string{field}}
			searchFn := searchQueries[field]
			if searchFn == nil {
				searchFn = DefaultSearchQuery
			}
			// The group is built apart from the main query, so an error a
			// search adds (a field it refuses) has to be passed on by hand.
			if isFirst {
				searchGroup = searchFn(searchGroup, search)
				isFirst = false
				if searchGroup.Error != nil {
					return nil, searchGroup.Error
				}
			} else {
				tempQuery := d.db.Model(&zero)
				tempQuery = searchFn(tempQuery, search)
				if tempQuery.Error != nil {
					return nil, tempQuery.Error
				}
				searchGroup = searchGroup.Or(tempQuery)
			}
		}
		if !isFirst {
			query = query.Where(searchGroup)
		}
	}

	idColumn := d.primaryKeyColumn()
	idSorted := false
	idDescending := false
	for _, sort := range request.Sorts {
		if sort.Direction != driver.Ascending && sort.Direction != driver.Descending {
			continue
		}
		sortFn := sortQueries[sort.Field]
		if sortFn == nil {
			sortFn = DefaultSortQuery
		}
		query = applyGrouped(query, func(q *gorm.DB) *gorm.DB { return sortFn(q, sort) })
		idDescending = sort.Direction == driver.Descending
		if column, err := fieldColumn(query, sort.Field, "sort"); (err == nil && strings.EqualFold(column.Name, idColumn)) || strings.EqualFold(sort.Field, core.GetIDFieldName[T]()) {
			idSorted = true
		}
	}
	if !idSorted {
		// Qualified: a global query that joins another table (Joins("Customer"))
		// made a bare id ambiguous.
		query.Order(clause.OrderByColumn{
			Column: clause.Column{Table: clause.CurrentTable, Name: idColumn},
			Desc:   idDescending,
		})
	}

	var totalCount int64
	if err := query.Count(&totalCount).Error; err != nil {
		return nil, err
	}

	models := make([]T, 0)
	offset := max(request.Offset, 0)
	limit := max(request.Limit, 1)
	err := query.Offset(offset).Limit(limit).Find(&models).Error
	if err != nil {
		return nil, fmt.Errorf("failed to execute query: %w", err)
	}

	return &driver.Page[T]{
		Models: models,
		Total:  totalCount,
	}, nil
}

func cloneQueryMap[K comparable, V any](source map[K]V) map[K]V {
	result := make(map[K]V, len(source))
	for key, value := range source {
		result[key] = value
	}
	return result
}

// keyIs matches the record whose primary key is id, and keyIn those whose key
// is among ids. GORM writes the key's column and table, quoted as the
// database needs, so a table named with a word SQL reserves (group, as GORM's
// singular naming names a Group model's table) or with capitals (which
// Postgres folds to lower case unless quoted) is found.
func (d *GormDriver[T]) keyIs(id string) clause.Expression {
	return clause.Eq{Column: d.keyColumn(), Value: id}
}

func (d *GormDriver[T]) keyIn(ids []string) clause.Expression {
	values := make([]any, len(ids))
	for i, id := range ids {
		values[i] = id
	}
	return clause.IN{Column: d.keyColumn(), Values: values}
}

func (d *GormDriver[T]) keyColumn() clause.Column {
	return clause.Column{Table: clause.CurrentTable, Name: d.primaryKeyColumn()}
}

func (d *GormDriver[T]) primaryKeyColumn() string {
	if key := d.primaryKeyField(); key != nil {
		return key.DBName
	}
	return "id"
}

// primaryKeyField is the model's primary key as GORM's schema parser sees
// it, or nil when the schema can't be parsed.
func (d *GormDriver[T]) primaryKeyField() *schema.Field {
	var zero T
	statement := &gorm.Statement{DB: d.db}
	if err := statement.Parse(&zero); err == nil && statement.Schema != nil {
		return statement.Schema.PrioritizedPrimaryField
	}
	return nil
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
