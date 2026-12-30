package gormdriver

import (
	"errors"
	"fmt"
	"reflect"

	"gorm.io/gorm"
	"gorm.io/gorm/callbacks"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/schema"

	"github.com/goiridium/iridium/core/driver"
)

// GORM runs a model's hooks on the value its statement is given. The driver
// gives its updates and deletes an empty model, so that they carry no
// conditions but the driver's own, and the code here runs the hooks around
// them, on the records.

// updateRecord writes the columns of record, a model, with query, the driver's
// update of it (lookup finds the record it is for), and then the relationships
// owned, compared with those of stored. The model's hooks run as they do for
// db.Save: BeforeSave and BeforeUpdate on the record with its new values, which
// are saved as the hooks leave them, and AfterUpdate and AfterSave once its
// relationships are stored.
func updateRecord(tx, query, lookup *gorm.DB, id string, record, stored reflect.Value, owned []*schema.Relationship) error {
	model := record.Addr().Interface()
	statement := query.Statement
	if err := statement.Parse(model); err != nil {
		return err
	}
	s := statement.Schema
	hooked := !statement.SkipHooks && (s.BeforeSave || s.BeforeUpdate || s.AfterUpdate || s.AfterSave)
	if hooked {
		if err := runHooks(query, model, callbacks.BeforeUpdate); err != nil {
			return err
		}
		// GORM dates an update only when it runs the hooks itself.
		for _, field := range s.Fields {
			if field.AutoUpdateTime > 0 {
				if err := field.Set(statement.Context, record, query.NowFunc()); err != nil {
					return err
				}
			}
		}
		statement.SkipHooks = true
	}
	if found, err := updated(query.Updates(model), lookup, record.Type()); err != nil {
		return err
	} else if !found {
		return fmt.Errorf("update: record with id %s %w in driver scope", id, driver.ErrNotFound)
	}
	if len(owned) > 0 {
		if err := saveRelationships(tx, record, stored, owned); err != nil {
			return err
		}
	}
	if hooked {
		return runHooks(query, model, callbacks.AfterUpdate)
	}
	return nil
}

// updated reports whether an update of one row, with this result, found it.
// Most databases count the rows an update finds. MySQL counts those it
// changes, so one that saves what is stored counts none, and lookup, a query
// for the row, tells whether it is there.
func updated(result, lookup *gorm.DB, model reflect.Type) (bool, error) {
	if result.Error != nil || result.RowsAffected != 0 {
		return result.RowsAffected == 1, result.Error
	}
	if lookup.Name() == "mysql" {
		// A plain read shows the row as it was when the transaction began. It
		// may have been deleted since.
		lookup = lookup.Clauses(clause.Locking{Strength: "UPDATE"})
	}
	err := lookup.Session(&gorm.Session{SkipHooks: true}).Take(reflect.New(model).Interface()).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return false, nil
	}
	return err == nil, err
}

// deleteRecords runs query, the driver's delete of records (a slice of
// pointers to models), given the model empty, with the hooks of each record
// around it.
func deleteRecords(query *gorm.DB, records, empty any) error {
	statement := query.Statement
	if err := statement.Parse(empty); err != nil {
		return err
	}
	hooked := !statement.SkipHooks && hasDeleteHooks(statement.Schema)
	if hooked {
		if err := runHooks(query, records, callbacks.BeforeDelete); err != nil {
			return err
		}
		statement.SkipHooks = true
	}
	if err := query.Delete(empty).Error; err != nil || !hooked {
		return err
	}
	return runHooks(query, records, callbacks.AfterDelete)
}

func hasDeleteHooks(s *schema.Schema) bool {
	return s.BeforeDelete || s.AfterDelete
}

// runHooks has GORM run the hooks of one of its callbacks on models, a pointer
// to a model or a slice of them. They get query's own statement, so what they
// add to it counts.
func runHooks(query *gorm.DB, models any, hooks func(*gorm.DB)) error {
	statement := query.Statement
	model, dest, value, skip := statement.Model, statement.Dest, statement.ReflectValue, statement.SkipHooks
	statement.Model, statement.Dest, statement.SkipHooks = models, models, false
	statement.ReflectValue = reflect.Indirect(reflect.ValueOf(models))
	hooks(query)
	statement.Model, statement.Dest, statement.ReflectValue, statement.SkipHooks = model, dest, value, skip
	return query.Error
}
