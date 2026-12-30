package gormdriver

import (
	"context"
	"maps"
	"reflect"
	"slices"
	"strings"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/schema"

	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/driver"
)

// GORM can't tell a zero that someone chose from a field nobody filled in.
// Where the column has a default, it stores that for both, and writes it into
// the record: a product saved with its switch off is on, under
// `gorm:"default:true"`. driver.WithZeros names the chosen ones, and insert
// stores those as they are.

// keptColumn starts the names that mark, among the columns an INSERT of GORM's
// omits, the ones insert adds to it. GORM hands them down to the INSERT of a
// related row with the others: "Lines.taxable" there is "taxable".
const keptColumn = "iridium:"

// chosenZero is a zero that someone chose for a column with another default.
type chosenZero struct {
	row   reflect.Value
	field *schema.Field
	// path is the relationship the row is in, from the records: "Lines.".
	path string
	// mayBeStored marks a related row that has its key already. GORM leaves
	// one that is stored as it is.
	mayBeStored bool
}

// insert creates dest, which holds records of the model s, and with related
// set their related rows. A query that selects columns gets GORM's own insert.
func insert(query *gorm.DB, s *schema.Schema, dest any, records []reflect.Value, related bool) error {
	held := collections.SetOf(driver.ZerosOf(query.Statement.Context)...)
	chosen := chosenZeros(query, s, records, related, held)
	if len(chosen) == 0 || len(query.Statement.Selects) > 0 {
		return query.Create(dest).Error
	}
	switch query.Dialector.Name() {
	case "mysql", "postgres":
		return keepZeros(query, chosen, held).Create(dest).Error
	case "sqlite":
		// It has no DEFAULT to write for the other rows of an INSERT.
		if !slices.ContainsFunc(chosen, func(zero chosenZero) bool { return givenByDatabase(zero.field) }) {
			return keepZeros(query, chosen, held).Create(dest).Error
		}
	}
	// Another database's INSERT may not be built from GORM's clauses (SQL
	// Server's isn't), so the zeros are written after it.
	return query.Session(&gorm.Session{DisableNestedTransaction: true}).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(dest).Error; err != nil {
			return err
		}
		return putBackZeros(tx, chosen)
	})
}

// chosenZeros returns the zeros among held, pointers to the fields of records
// and with related set of their related rows, that GORM would replace.
func chosenZeros(query *gorm.DB, s *schema.Schema, records []reflect.Value, related bool, held collections.Set[any]) []chosenZero {
	if len(held) == 0 {
		return nil
	}
	ctx, omits := query.Statement.Context, query.Statement.Omits
	var chosen []chosenZero
	eachInserted(ctx, s, records, related, func(s *schema.Schema, rel *schema.Relationship, path string, row reflect.Value) bool {
		for _, name := range s.DBNames {
			field := s.FieldsByDBName[name]
			if !field.HasDefaultValue || field.PrimaryKey || field.AutoIncrement || !field.Creatable ||
				field.DefaultValueInterface != nil && reflect.ValueOf(field.DefaultValueInterface).IsZero() ||
				slices.Contains(omits, path+name) || slices.Contains(omits, path+field.Name) ||
				!isChosen(ctx, held, field, row) {
				continue
			}
			chosen = append(chosen, chosenZero{
				row: row, field: field, path: path,
				mayBeStored: rel != nil && (rel.Type == schema.BelongsTo || rel.Type == schema.Many2Many) && rowKey(ctx, s, row) != "",
			})
		}
		return true
	})
	return chosen
}

// isChosen reports whether field is zero in row and held has a pointer to it.
func isChosen(ctx context.Context, held collections.Set[any], field *schema.Field, row reflect.Value) bool {
	// The value is nil when a struct the field is embedded in is, and asking
	// for the field itself would fill that in.
	value, zero := field.ValueOf(ctx, row)
	return zero && value != nil && held.Contains(field.ReflectValueOf(ctx, row).Addr().Interface())
}

// givenByDatabase reports whether only the database knows field's default: an
// expression, or one the tag leaves out.
func givenByDatabase(field *schema.Field) bool {
	return field.DefaultValueInterface == nil && !strings.EqualFold(field.DefaultValue, "null")
}

// keepZeros returns query with the columns of the chosen zeros left out of
// what GORM inserts, and added to its INSERT with what the rows hold then: a
// hook of theirs can have changed it.
func keepZeros(query *gorm.DB, chosen []chosenZero, held collections.Set[any]) *gorm.DB {
	omits := slices.Clone(query.Statement.Omits)
	for _, zero := range chosen {
		if mark := zero.path + keptColumn + zero.field.DBName; !slices.Contains(omits, mark) {
			omits = append(omits, mark, zero.path+zero.field.DBName)
		}
	}
	query = query.Omit(omits...).Session(&gorm.Session{})
	builders := maps.Clone(query.ClauseBuilders)
	if builders == nil {
		builders = map[string]clause.ClauseBuilder{}
	}
	build, ok := builders["VALUES"]
	if !ok {
		build = clause.Clause.Build
	}
	builders["VALUES"] = func(c clause.Clause, builder clause.Builder) {
		if stmt, ok := builder.(*gorm.Statement); ok && stmt.Schema != nil {
			if values, ok := c.Expression.(clause.Values); ok {
				c.Expression = addKeptColumns(stmt, values, held)
			}
		}
		build(c, builder)
	}
	query.ClauseBuilders = builders
	return query
}

// addKeptColumns returns the values of an INSERT with the columns that
// keepZeros left out of it.
func addKeptColumns(stmt *gorm.Statement, values clause.Values, held collections.Set[any]) clause.Values {
	var added []string
	for _, name := range stmt.Schema.DBNames {
		if slices.Contains(stmt.Omits, keptColumn+name) {
			added = append(added, name)
		}
	}
	inserted := rows(stmt.ReflectValue)
	if len(added) == 0 || len(inserted) != len(values.Values) {
		// GORM has refused the insert when it holds a nil row.
		return values
	}
	written := make([][]any, len(values.Values))
	for i, row := range values.Values {
		written[i] = slices.Clip(row)
		for _, name := range added {
			written[i] = append(written[i], keptValue(stmt, stmt.Schema.FieldsByDBName[name], inserted[i], held))
		}
	}
	columns := slices.Clip(values.Columns)
	for _, name := range added {
		columns = append(columns, clause.Column{Name: name})
	}
	if c, ok := stmt.Clauses["ON CONFLICT"]; ok {
		if conflict, ok := c.Expression.(clause.OnConflict); ok && conflict.UpdateAll {
			conflict.DoNothing = false
			conflict.DoUpdates = append(slices.Clip(conflict.DoUpdates), clause.AssignmentColumns(added)...)
			c.Expression = conflict
			stmt.Clauses["ON CONFLICT"] = c
		}
	}
	return clause.Values{Columns: columns, Values: written}
}

// keptValue returns what row holds in field, or as GORM does its default when
// that is a zero nobody chose.
func keptValue(stmt *gorm.Statement, field *schema.Field, row reflect.Value, held collections.Set[any]) any {
	value, zero := field.ValueOf(stmt.Context, row)
	switch {
	case !zero || isChosen(stmt.Context, held, field, row):
		return value
	case field.DefaultValueInterface != nil:
		stmt.AddError(field.Set(stmt.Context, row, field.DefaultValueInterface))
		return field.DefaultValueInterface
	case givenByDatabase(field):
		return stmt.DefaultValueOf(field)
	}
	return nil
}

// putBackZeros writes the chosen zeros over the defaults that GORM stored for
// them, and into the records. What a hook of the record's put there stays,
// unless it is the default as well.
func putBackZeros(tx *gorm.DB, chosen []chosenZero) error {
	ctx := tx.Statement.Context
	for _, zero := range chosen {
		field := zero.field
		if zero.mayBeStored || len(field.Schema.PrimaryFields) == 0 {
			continue
		}
		if now, isZero := field.ValueOf(ctx, zero.row); !isZero && field.DefaultValueInterface != nil {
			unfilled := reflect.New(field.Schema.ModelType).Elem()
			if err := field.Set(ctx, unfilled, field.DefaultValueInterface); err != nil {
				return err
			}
			if given, _ := field.ValueOf(ctx, unfilled); !sameColumnValue(now, given) {
				continue
			}
		}
		row := tx.Session(&gorm.Session{NewDB: true}).Model(zero.row.Addr().Interface())
		if err := row.UpdateColumn(field.DBName, reflect.Zero(field.FieldType).Interface()).Error; err != nil {
			return err
		}
	}
	return nil
}
