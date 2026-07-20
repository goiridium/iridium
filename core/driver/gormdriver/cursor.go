package gormdriver

import (
	"context"
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/enum"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"
	"gorm.io/gorm/schema"
)

type gormCursorTerm struct {
	sort   driver.CursorSort
	field  *schema.Field
	column clause.Column
}

func (d *GormDriver[T]) queryCursorPage(query *gorm.DB, columns []driver.IDriverColumn[T], ctx *ctxDriver.Column, totalCount int64) (*QueryResult[T], error) {
	if _, hasUntrackedOrder := query.Statement.Clauses["ORDER BY"]; hasUntrackedOrder {
		return nil, fmt.Errorf("cursor pagination cannot infer an ORDER BY added outside the table sort; express the ordering as table columns or use a cursor-capable custom driver")
	}
	terms, err := d.cursorTerms(columns, ctx)
	if err != nil {
		return nil, err
	}
	sorts := make([]driver.CursorSort, len(terms))
	for i, term := range terms {
		sorts[i] = term.sort
	}
	scope := driver.CursorScope(ctx.TableRequest, sorts)
	values, err := driver.DecodeCursor(ctx.TableRequest.Cursor, scope, sorts)
	if err != nil {
		return nil, err
	}

	previous := ctx.TableRequest.CursorDirection == "previous"
	if len(values) > 0 {
		predicate, err := gormCursorPredicate(terms, values, !previous)
		if err != nil {
			return nil, err
		}
		query = query.Where(predicate)
	}
	for _, term := range terms {
		descending := term.sort.Direction == enum.SORTDESCENDING
		if previous {
			descending = !descending
		}
		nullDirection := "ASC"
		if previous {
			nullDirection = "DESC"
		}
		query = query.Order(clause.Expr{
			SQL:                "CASE WHEN ? IS NULL THEN 1 ELSE 0 END " + nullDirection,
			Vars:               []any{term.column},
			WithoutParentheses: true,
		})
		query = query.Order(clause.OrderByColumn{Column: term.column, Desc: descending})
	}

	_, limit := ctx.PaginationBounds()
	models := make([]T, 0, limit+1)
	if err := query.Limit(limit + 1).Find(&models).Error; err != nil {
		return nil, fmt.Errorf("execute cursor query: %w", err)
	}

	hasExtra := len(models) > limit
	startCursor := ctx.TableRequest.Cursor
	if previous {
		startCursor = ""
		if hasExtra {
			startCursor, err = encodeGormCursor(scope, terms, &models[limit])
			if err != nil {
				return nil, err
			}
		}
		if hasExtra {
			models = models[:limit]
		}
		slices.Reverse(models)
	} else if hasExtra {
		models = models[:limit]
	}

	cursors := make([]string, len(models))
	for i := range models {
		cursors[i], err = encodeGormCursor(scope, terms, &models[i])
		if err != nil {
			return nil, err
		}
	}

	return &QueryResult[T]{
		Models:          models,
		Cursors:         cursors,
		Count:           totalCount,
		StartCursor:     startCursor,
		HasNextPage:     (!previous && hasExtra) || (previous && ctx.TableRequest.Cursor != ""),
		HasPreviousPage: (previous && hasExtra) || (!previous && ctx.TableRequest.Cursor != ""),
	}, nil
}

func (d *GormDriver[T]) cursorTerms(columns []driver.IDriverColumn[T], ctx *ctxDriver.Column) ([]gormCursorTerm, error) {
	var zero T
	statement := &gorm.Statement{DB: d.db}
	if err := statement.Parse(&zero); err != nil {
		return nil, fmt.Errorf("parse cursor model: %w", err)
	}
	if statement.Schema == nil || statement.Schema.PrioritizedPrimaryField == nil {
		return nil, fmt.Errorf("cursor pagination requires a primary key")
	}

	columnMap := make(map[string]driver.IDriverColumn[T], len(columns))
	for _, column := range columns {
		columnMap[column.GetKey()] = column
	}

	terms := make([]gormCursorTerm, 0, len(ctx.TableRequest.Sort)+1)
	idField := statement.Schema.PrioritizedPrimaryField
	idSorted := false
	idDirection := enum.SORTASCENDING
	for _, tableSort := range ctx.TableRequest.Sort {
		if tableSort.Direction == enum.SORTNONE {
			continue
		}
		column, ok := columnMap[tableSort.Column]
		if !ok {
			return nil, fmt.Errorf("cursor sort column %q is not available to the driver", tableSort.Column)
		}
		if column.UsingCustomSortQuery() {
			return nil, fmt.Errorf("cursor pagination cannot infer the keyset for custom GORM sort %q; use a cursor-capable custom driver", tableSort.Column)
		}
		field := statement.Schema.LookUpField(tableSort.Column)
		if field == nil || strings.Contains(tableSort.Column, ".") {
			return nil, fmt.Errorf("cursor sort %q must resolve to a direct model field", tableSort.Column)
		}
		terms = append(terms, gormCursorTerm{
			sort:   driver.CursorSort{Column: field.Name, Direction: tableSort.Direction},
			field:  field,
			column: clause.Column{Name: field.DBName},
		})
		idDirection = tableSort.Direction
		if field.DBName == idField.DBName {
			idSorted = true
		}
	}
	if !idSorted {
		terms = append(terms, gormCursorTerm{
			sort:   driver.CursorSort{Column: idField.Name, Direction: idDirection},
			field:  idField,
			column: clause.Column{Name: idField.DBName},
		})
	}
	return terms, nil
}

func encodeGormCursor[T core.Model](scope string, terms []gormCursorTerm, model *T) (string, error) {
	modelValue := reflect.ValueOf(model)
	values := make([]driver.CursorValue, len(terms))
	for i, term := range terms {
		value, _ := term.field.ValueOf(context.Background(), modelValue)
		encoded, err := json.Marshal(value)
		if err != nil {
			return "", fmt.Errorf("encode cursor field %q: %w", term.field.Name, err)
		}
		values[i] = driver.CursorValue{Column: term.sort.Column, Value: encoded}
	}
	return driver.EncodeCursor(scope, values)
}

func gormCursorPredicate(terms []gormCursorTerm, values []driver.CursorValue, after bool) (clause.Expression, error) {
	branches := make([]clause.Expression, 0, len(terms))
	prefix := make([]clause.Expression, 0, len(terms))
	for i, term := range terms {
		value, isNull, err := decodeGormCursorValue(term, values[i].Value)
		if err != nil {
			return nil, err
		}
		if comparison := gormCursorComparison(term, value, isNull, after); comparison != nil {
			branch := append(append([]clause.Expression(nil), prefix...), comparison)
			branches = append(branches, clause.And(branch...))
		}
		prefix = append(prefix, clause.Eq{Column: term.column, Value: value})
	}
	if len(branches) == 0 {
		return clause.Expr{SQL: "1 = 0"}, nil
	}
	return clause.Or(branches...), nil
}

func decodeGormCursorValue(term gormCursorTerm, raw json.RawMessage) (any, bool, error) {
	if string(raw) == "null" {
		return nil, true, nil
	}
	target := reflect.New(term.field.FieldType)
	if err := json.Unmarshal(raw, target.Interface()); err != nil {
		return nil, false, fmt.Errorf("decode cursor field %q: %w", term.field.Name, err)
	}
	return target.Elem().Interface(), false, nil
}

func gormCursorComparison(term gormCursorTerm, value any, isNull, after bool) clause.Expression {
	if isNull {
		if after {
			return nil
		}
		return clause.Neq{Column: term.column, Value: nil}
	}

	ascending := term.sort.Direction == enum.SORTASCENDING
	greater := after == ascending
	var comparison clause.Expression
	if greater {
		comparison = clause.Gt{Column: term.column, Value: value}
	} else {
		comparison = clause.Lt{Column: term.column, Value: value}
	}
	if after {
		return clause.Or(clause.Eq{Column: term.column, Value: nil}, comparison)
	}
	return clause.And(clause.Neq{Column: term.column, Value: nil}, comparison)
}
