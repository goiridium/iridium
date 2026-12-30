package gormdriver

import (
	"context"
	sqldriver "database/sql/driver"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/schema"

	"github.com/goiridium/iridium/core/driver"
)

// The code here is the same for every model, so it works on reflect values
// and GORM's schema rather than on T: a generic copy would be compiled and
// linked for every model.

// ownedRelationships returns the relationships of s that relations name at
// their first step ("Lines" for "Lines.Product"), each once, in order. A name
// that is not a relationship (a serialized or embedded field) is left out.
func ownedRelationships(s *schema.Schema, relations []string) []*schema.Relationship {
	if s == nil {
		return nil
	}
	seen := make(map[string]bool, len(relations))
	var owned []*schema.Relationship
	for _, path := range relations {
		name, _, _ := strings.Cut(path, ".")
		if seen[name] {
			continue
		}
		seen[name] = true
		if rel, ok := s.Relationships.Relations[name]; ok {
			owned = append(owned, rel)
		}
	}
	return owned
}

// saveRelationships writes the edits item holds to the relationships named,
// compared with stored, the same record as the database holds it with those
// relationships loaded. Only what changed is written, so a relationship a
// form only reads is left untouched. Rows of a related record are saved
// without their own relationships: one level, as a form's fields reach them.
//
//   - belongs-to: the related row's changed columns, if the record still
//     points at it. A changed key (a select) wins over a related row still
//     loaded on the model, and a row with no key is not created.
//   - has-one and has-many: a new row is created under the record, a row of
//     the record is updated, and a stored row that is gone is deleted. A row
//     is new when it has no key yet, or one that the app gives (a line's
//     number, a code the user types) and no row of the record has. A key that
//     is taken is refused, and so is one from the database that no row of the
//     record has: that row was deleted, or is another record's.
//   - many-to-many: the join rows follow the related keys; the related rows
//     themselves are not edited.
//
// A nil pointer leaves a belongs-to or has-one alone: a form has no way to
// remove one. A nil slice is a list with no rows, as a form saves one whose
// rows were all removed: naming a relationship says the model holds it.
func saveRelationships(tx *gorm.DB, item, stored reflect.Value, owned []*schema.Relationship) error {
	ctx := tx.Statement.Context
	for _, rel := range owned {
		current := rel.Field.ReflectValueOf(ctx, item)
		if current.Kind() == reflect.Pointer && current.IsNil() {
			continue
		}
		previous := rel.Field.ReflectValueOf(ctx, stored)
		var err error
		switch rel.Type {
		case schema.BelongsTo:
			err = saveBelongsTo(tx, rel, item, current, previous)
		case schema.HasOne:
			err = saveOwnedRows(tx, rel, item, rows(current), rows(previous))
		case schema.HasMany:
			err = saveOwnedRows(tx, rel, item, rows(current), rows(previous))
		case schema.Many2Many:
			err = saveJoinRows(tx, rel, item, rows(current), rows(previous))
		}
		if err != nil {
			return fmt.Errorf("update: relationship %s: %w", rel.Name, err)
		}
	}
	return nil
}

func saveBelongsTo(tx *gorm.DB, rel *schema.Relationship, item, current, previous reflect.Value) error {
	ctx := tx.Statement.Context
	row, ok := oneRow(current)
	if !ok {
		return nil
	}
	for _, ref := range rel.References {
		if ref.PrimaryKey == nil || ref.ForeignKey == nil {
			return nil
		}
		key, zero := ref.PrimaryKey.ValueOf(ctx, row)
		if zero {
			return nil
		}
		held, _ := ref.ForeignKey.ValueOf(ctx, item)
		if !sameKey(key, held) {
			return nil
		}
	}
	before, ok := oneRow(previous)
	if !ok || rowKey(ctx, rel.FieldSchema, before) != rowKey(ctx, rel.FieldSchema, row) {
		return nil
	}
	return updateRow(tx, rel.FieldSchema, row, before, nil)
}

// saveOwnedRows saves the has-one or has-many rows of the record item.
func saveOwnedRows(tx *gorm.DB, rel *schema.Relationship, item reflect.Value, current, previous []reflect.Value) error {
	ctx := tx.Statement.Context
	if len(rel.FieldSchema.PrimaryFields) == 0 {
		return fmt.Errorf("%s has no primary key to match rows by", rel.FieldSchema.Name)
	}
	stored := make(map[string]reflect.Value, len(previous))
	for _, row := range previous {
		stored[rowKey(ctx, rel.FieldSchema, row)] = row
	}
	if rel.Type == schema.HasOne {
		// An empty struct held by value is one that no edit reached.
		current = slices.DeleteFunc(current, reflect.Value.IsZero)
	}
	held := make(map[string]bool, len(current))
	for _, row := range current {
		if err := setOwner(ctx, rel, item, row); err != nil {
			return err
		}
		held[rowKey(ctx, rel.FieldSchema, row)] = true
	}
	under := rel.ToQueryConditions(ctx, item)
	// The rows taken out go first: another row can hold a value of theirs that
	// only one may have.
	for _, row := range previous {
		if held[rowKey(ctx, rel.FieldSchema, row)] {
			continue
		}
		if err := tx.Where(clause.And(under...)).Delete(row.Addr().Interface()).Error; err != nil {
			return err
		}
	}
	saved := make(map[string]bool, len(current))
	for _, row := range current {
		key := rowKey(ctx, rel.FieldSchema, row)
		before, ok := stored[key]
		var err error
		switch {
		case ok && !saved[key]:
			err = updateRow(tx, rel.FieldSchema, row, before, under)
		case key != "" && saved[key]:
			err = fmt.Errorf("two rows have the key %s", keyText(key))
		case key != "" && givesKeys(rel.FieldSchema):
			err = fmt.Errorf("row %s is %w under this record", keyText(key), driver.ErrNotFound)
		default:
			// An insert never takes a row that is there: the database refuses
			// its key.
			added := []reflect.Value{row}
			err = insert(tx.Omit(clause.Associations), rel.FieldSchema, row.Addr().Interface(), added, false)
			err = refuseEmptyKey(tx, rel.FieldSchema, added, false, err)
		}
		if err != nil {
			return err
		}
		saved[key] = true
	}
	return nil
}

// refuseTakenRows refuses new records, structs of the model s, with a has-one
// or has-many row whose key a stored row has. GORM moves the stored row under
// the record, and drops what the new one holds. The app may mean to move a row:
// one that holds what is stored, its owner included, was loaded for that.
//
// Only a key that the app gives can be another row's by mistake: a product's
// variant under the code the user typed. One that names its owner can't.
func refuseTakenRows(tx *gorm.DB, s *schema.Schema, records []reflect.Value) error {
	ctx := tx.Statement.Context
	var models []*schema.Schema
	keyed := map[*schema.Schema]map[string]reflect.Value{}
	eachInserted(ctx, s, records, true, func(s *schema.Schema, rel *schema.Relationship, _ string, row reflect.Value) bool {
		if rel == nil || rel.Type != schema.HasOne && rel.Type != schema.HasMany || givesKeys(s) ||
			slices.ContainsFunc(rel.References, func(ref *schema.Reference) bool { return ref.ForeignKey.PrimaryKey }) {
			return true
		}
		if key := rowKey(ctx, s, row); key != "" {
			if keyed[s] == nil {
				models, keyed[s] = append(models, s), map[string]reflect.Value{}
			}
			keyed[s][key] = row
		}
		return true
	})
	for _, model := range models {
		var values [][]any
		for _, row := range keyed[model] {
			value := make([]any, len(model.PrimaryFields))
			for i, field := range model.PrimaryFields {
				value[i], _ = field.ValueOf(ctx, row)
			}
			values = append(values, value)
		}
		column, in := schema.ToQueryValues(clause.CurrentTable, model.PrimaryFieldDBNames, values)
		stored := reflect.New(reflect.SliceOf(model.ModelType))
		err := tx.Session(&gorm.Session{SkipHooks: true}).Where(clause.IN{Column: column, Values: in}).Find(stored.Interface()).Error
		if err != nil {
			return err
		}
		for _, was := range rows(stored.Elem()) {
			key := rowKey(ctx, model, was)
			if row, ok := keyed[model][key]; ok && !sameRow(ctx, model, row, was) {
				return fmt.Errorf("gormdriver: a %s with the key %s is stored already", model.Name, keyText(key))
			}
		}
	}
	return nil
}

// sameRow reports whether two rows of the model s hold the same columns.
func sameRow(ctx context.Context, s *schema.Schema, a, b reflect.Value) bool {
	for _, field := range s.Fields {
		if field.DBName == "" {
			continue
		}
		x, _ := field.ValueOf(ctx, a)
		y, _ := field.ValueOf(ctx, b)
		if !sameColumnValue(x, y) {
			return false
		}
	}
	return true
}

// eachInserted calls visit for each of records, structs of the model s, and
// with related set for the rows GORM inserts with them, each with the
// relationship it is in, which is nil for a record, and the path to that:
// "Lines.Parts.". It stops when visit returns false.
func eachInserted(ctx context.Context, s *schema.Schema, records []reflect.Value, related bool, visit func(s *schema.Schema, rel *schema.Relationship, path string, row reflect.Value) bool) {
	// Related records can point back at each other.
	seen := map[any]bool{}
	var walk func(s *schema.Schema, rel *schema.Relationship, path string, found []reflect.Value) bool
	walk = func(s *schema.Schema, rel *schema.Relationship, path string, found []reflect.Value) bool {
		if s == nil {
			return true
		}
		for _, row := range found {
			if seen[row.Addr().Interface()] {
				continue
			}
			seen[row.Addr().Interface()] = true
			if !visit(s, rel, path, row) {
				return false
			}
			if !related {
				continue
			}
			for _, rel := range slices.Concat(s.Relationships.BelongsTo, s.Relationships.HasOne, s.Relationships.HasMany, s.Relationships.Many2Many) {
				// GORM leaves out a relationship that holds nothing.
				if _, zero := rel.Field.ValueOf(ctx, row); !zero && !walk(rel.FieldSchema, rel, path+rel.Name+".", rows(rel.Field.ReflectValueOf(ctx, row))) {
					return false
				}
			}
		}
		return true
	}
	walk(s, nil, "", records)
}

// saveJoinRows points the record's many-to-many join rows at the related
// keys current holds, when they differ from those stored.
func saveJoinRows(tx *gorm.DB, rel *schema.Relationship, item reflect.Value, current, previous []reflect.Value) error {
	ctx := tx.Statement.Context
	keys := func(rows []reflect.Value) (map[string]bool, error) {
		set := make(map[string]bool, len(rows))
		for _, row := range rows {
			key := rowKey(ctx, rel.FieldSchema, row)
			if key == "" {
				return nil, fmt.Errorf("a %s without a key cannot be linked", rel.FieldSchema.Name)
			}
			set[key] = true
		}
		return set, nil
	}
	now, err := keys(current)
	if err != nil {
		return err
	}
	before, _ := keys(previous)
	if reflect.DeepEqual(now, before) {
		return nil
	}
	values := make([]any, len(current))
	for i, row := range current {
		values[i] = row.Addr().Interface()
	}
	if join := rel.JoinTable; !join.BeforeSave && !join.BeforeCreate && !join.AfterCreate && !join.AfterSave && !hasDeleteHooks(join) {
		// GORM saves the record once more on the way, which would run its hooks
		// a second time. A join row with hooks of its own needs them.
		tx = tx.Session(&gorm.Session{SkipHooks: true})
	}
	// Omitting what is under the relationship leaves the related rows as they
	// are. Omitting the relationship would leave out its join rows too.
	return tx.Model(item.Addr().Interface()).Omit(rel.Name + ".*").Association(rel.Name).Replace(values...)
}

// updateRow writes the columns of row that differ from before, and what the
// row's own hooks change with them, within the extra conditions given.
func updateRow(tx *gorm.DB, s *schema.Schema, row, before reflect.Value, conditions []clause.Expression) error {
	ctx := tx.Statement.Context
	var changed []string
	for _, field := range s.Fields {
		if field.DBName == "" || field.PrimaryKey || !field.Updatable {
			continue
		}
		now, _ := field.ValueOf(ctx, row)
		was, _ := field.ValueOf(ctx, before)
		if !sameColumnValue(now, was) {
			changed = append(changed, field.DBName)
		}
	}
	if len(changed) == 0 {
		return nil
	}
	if s.BeforeSave || s.BeforeUpdate {
		// A hook may change any column, so all of them are saved.
		changed = []string{"*"}
	}
	query, lookup := tx.Model(row.Addr().Interface()), tx.Where(before.Addr().Interface(), primaryKeys(s)...)
	if len(conditions) > 0 {
		query, lookup = query.Where(clause.And(conditions...)), lookup.Where(clause.And(conditions...))
	}
	result := query.Select(changed).Omit(clause.Associations).Updates(row.Addr().Interface())
	if found, err := updated(result, lookup, row.Type()); err != nil {
		return err
	} else if !found {
		return fmt.Errorf("row %s %w", keyText(rowKey(ctx, s, row)), driver.ErrNotFound)
	}
	return nil
}

// sameColumnValue reports whether now and was write the same value to a
// column. A time is the instant it names: a form decodes one in the app's
// zone, and a database driver reads it back in another, which is no change.
// A value that writes itself (sql.NullTime) is compared by what it writes.
func sameColumnValue(now, was any) bool {
	if reflect.DeepEqual(now, was) {
		return true
	}
	if a, ok := now.(sqldriver.Valuer); ok {
		if b, ok := was.(sqldriver.Valuer); ok {
			x, errA := a.Value()
			y, errB := b.Value()
			if errA != nil || errB != nil {
				return false
			}
			if reflect.DeepEqual(x, y) {
				return true
			}
			now, was = x, y
		}
	}
	a, okA := instantOf(now)
	b, okB := instantOf(was)
	return okA && okB && a.Equal(b)
}

func instantOf(v any) (time.Time, bool) {
	switch t := v.(type) {
	case time.Time:
		return t, true
	case *time.Time:
		if t != nil {
			return *t, true
		}
	}
	return time.Time{}, false
}

// setOwner points row's foreign key at the record item.
func setOwner(ctx context.Context, rel *schema.Relationship, item, row reflect.Value) error {
	for _, ref := range rel.References {
		if !ref.OwnPrimaryKey && ref.PrimaryValue == "" {
			continue
		}
		var value any = ref.PrimaryValue
		if ref.PrimaryKey != nil {
			value, _ = ref.PrimaryKey.ValueOf(ctx, item)
		}
		if err := ref.ForeignKey.Set(ctx, row, value); err != nil {
			return err
		}
	}
	return nil
}

// givesKeys reports whether the database gives rows of s their keys, or a part
// of them: it numbers them, or has a default for them.
func givesKeys(s *schema.Schema) bool {
	return slices.ContainsFunc(s.PrimaryFields, func(field *schema.Field) bool { return field.HasDefaultValue })
}

// rowKey returns row's primary key as one string, or "" when it is zero or
// the database has yet to give its part.
func rowKey(ctx context.Context, s *schema.Schema, row reflect.Value) string {
	parts := make([]string, 0, len(s.PrimaryFields))
	allZero := true
	for _, field := range s.PrimaryFields {
		value, zero := field.ValueOf(ctx, row)
		if zero && field.HasDefaultValue {
			return ""
		}
		if !zero {
			allZero = false
		}
		parts = append(parts, fmt.Sprint(value))
	}
	if allZero {
		return ""
	}
	return strings.Join(parts, "\x00")
}

// primaryKeys are the fields of s's key, as a condition on a struct names them.
func primaryKeys(s *schema.Schema) []any {
	names := make([]any, len(s.PrimaryFields))
	for i, field := range s.PrimaryFields {
		names[i] = field.Name
	}
	return names
}

// keyText is a row's key as an error shows it.
func keyText(key string) string {
	return strings.ReplaceAll(key, "\x00", ", ")
}

// sameKey compares a key with a foreign key, which may be held as a pointer
// or another integer type.
func sameKey(a, b any) bool {
	deref := func(v any) any {
		rv := reflect.ValueOf(v)
		for rv.Kind() == reflect.Pointer && !rv.IsNil() {
			rv = rv.Elem()
		}
		if !rv.IsValid() || rv.Kind() == reflect.Pointer {
			return nil
		}
		return rv.Interface()
	}
	return fmt.Sprint(deref(a)) == fmt.Sprint(deref(b))
}

// oneRow returns the addressable struct a belongs-to or has-one field holds.
func oneRow(v reflect.Value) (reflect.Value, bool) {
	if v.Kind() == reflect.Pointer {
		if v.IsNil() {
			return reflect.Value{}, false
		}
		v = v.Elem()
	}
	return v, v.Kind() == reflect.Struct && v.CanAddr()
}

// rows returns the addressable structs a relationship field holds: none or
// one for belongs-to and has-one, each element for has-many and many-to-many.
func rows(v reflect.Value) []reflect.Value {
	if v.Kind() != reflect.Slice {
		if row, ok := oneRow(v); ok {
			return []reflect.Value{row}
		}
		return nil
	}
	out := make([]reflect.Value, 0, v.Len())
	for i := range v.Len() {
		if row, ok := oneRow(v.Index(i)); ok {
			out = append(out, row)
		}
	}
	return out
}
