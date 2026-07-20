package slicedriver

import (
	"encoding/json"
	"fmt"
	"reflect"
	"sort"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/enum"
)

type sliceCursorTerm struct {
	sort  driver.CursorSort
	field fieldCache
	id    bool
}

type sliceCursorPage struct {
	indices         []int
	cursors         []string
	startCursor     string
	hasNextPage     bool
	hasPreviousPage bool
}

type decodedSliceCursorValue struct {
	value  reflect.Value
	isNull bool
}

func (d *SliceDriver[T]) applyCursorPagination(indices []int, columns []driver.IDriverColumn[T], ctx *ctxDriver.Column, fieldMap map[string]fieldCache) (*sliceCursorPage, error) {
	terms, err := sliceCursorTerms[T](columns, ctx, fieldMap)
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
	decoded, err := decodeSliceCursorValues[T](terms, values)
	if err != nil {
		return nil, err
	}

	sort.SliceStable(indices, func(i, j int) bool {
		return compareSliceModels(d.store.Get(indices[i]), d.store.Get(indices[j]), terms) < 0
	})

	previous := ctx.TableRequest.CursorDirection == "previous"
	eligible := indices
	if len(decoded) > 0 {
		eligible = make([]int, 0, len(indices))
		for _, index := range indices {
			comparison := compareSliceModelToCursor(d.store.Get(index), terms, decoded)
			if (!previous && comparison > 0) || (previous && comparison < 0) {
				eligible = append(eligible, index)
			}
		}
	}

	_, limit := ctx.PaginationBounds()
	page := &sliceCursorPage{startCursor: ctx.TableRequest.Cursor}
	if previous {
		page.startCursor = ""
		start := max(0, len(eligible)-limit)
		page.hasPreviousPage = start > 0
		page.hasNextPage = ctx.TableRequest.Cursor != ""
		if start > 0 {
			page.startCursor, err = encodeSliceCursor(scope, terms, d.store.Get(eligible[start-1]))
			if err != nil {
				return nil, err
			}
		}
		page.indices = eligible[start:]
	} else {
		end := min(len(eligible), limit)
		page.hasNextPage = end < len(eligible)
		page.hasPreviousPage = ctx.TableRequest.Cursor != ""
		page.indices = eligible[:end]
	}

	page.cursors = make([]string, len(page.indices))
	for i, index := range page.indices {
		page.cursors[i], err = encodeSliceCursor(scope, terms, d.store.Get(index))
		if err != nil {
			return nil, err
		}
	}
	return page, nil
}

func sliceCursorTerms[T core.Model](columns []driver.IDriverColumn[T], ctx *ctxDriver.Column, fieldMap map[string]fieldCache) ([]sliceCursorTerm, error) {
	columnMap := make(map[string]driver.IDriverColumn[T], len(columns))
	for _, column := range columns {
		columnMap[column.GetKey()] = column
	}
	idField := core.GetIDFieldName[T]()
	terms := make([]sliceCursorTerm, 0, len(ctx.TableRequest.Sort)+1)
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
			return nil, fmt.Errorf("cursor pagination cannot infer the keyset for custom slice sort %q; use a cursor-capable custom driver", tableSort.Column)
		}
		field, ok := fieldMap[tableSort.Column]
		if !ok || !field.valid {
			return nil, fmt.Errorf("cursor sort %q must resolve to a model field", tableSort.Column)
		}
		isID := tableSort.Column == idField
		terms = append(terms, sliceCursorTerm{
			sort:  driver.CursorSort{Column: tableSort.Column, Direction: tableSort.Direction},
			field: field,
			id:    isID,
		})
		idDirection = tableSort.Direction
		idSorted = idSorted || isID
	}
	if !idSorted {
		field, ok := fieldMap[idField]
		if !ok || !field.valid {
			return nil, fmt.Errorf("cursor pagination requires model ID field %q", idField)
		}
		terms = append(terms, sliceCursorTerm{
			sort:  driver.CursorSort{Column: idField, Direction: idDirection},
			field: field,
			id:    true,
		})
	}
	return terms, nil
}

func encodeSliceCursor[T core.Model](scope string, terms []sliceCursorTerm, model *T) (string, error) {
	values := make([]driver.CursorValue, len(terms))
	for i, term := range terms {
		var value any
		if term.id {
			value = core.GetID(model)
		} else {
			field, isNull := sliceCursorField(model, term)
			if !isNull {
				value = field.Interface()
			}
		}
		encoded, err := json.Marshal(value)
		if err != nil {
			return "", fmt.Errorf("encode cursor field %q: %w", term.sort.Column, err)
		}
		values[i] = driver.CursorValue{Column: term.sort.Column, Value: encoded}
	}
	return driver.EncodeCursor(scope, values)
}

func decodeSliceCursorValues[T core.Model](terms []sliceCursorTerm, values []driver.CursorValue) ([]decodedSliceCursorValue, error) {
	if len(values) == 0 {
		return nil, nil
	}
	modelType := reflect.TypeFor[T]()
	if modelType.Kind() == reflect.Pointer {
		modelType = modelType.Elem()
	}
	decoded := make([]decodedSliceCursorValue, len(terms))
	for i, term := range terms {
		if string(values[i].Value) == "null" {
			decoded[i].isNull = true
			continue
		}
		if term.id {
			var id string
			if err := json.Unmarshal(values[i].Value, &id); err != nil {
				return nil, fmt.Errorf("decode cursor ID: %w", err)
			}
			decoded[i].value = reflect.ValueOf(id)
			continue
		}
		fieldType := modelType.FieldByIndex(term.field.index).Type
		target := reflect.New(fieldType)
		if err := json.Unmarshal(values[i].Value, target.Interface()); err != nil {
			return nil, fmt.Errorf("decode cursor field %q: %w", term.sort.Column, err)
		}
		decoded[i].value = target.Elem()
	}
	return decoded, nil
}

func compareSliceModels[T core.Model](a, b *T, terms []sliceCursorTerm) int {
	for _, term := range terms {
		var comparison int
		if term.id {
			comparison = compareIDStrings(core.GetID(a), core.GetID(b))
		} else {
			aValue, aNull := sliceCursorField(a, term)
			bValue, bNull := sliceCursorField(b, term)
			comparison = compareSliceCursorValues(aValue, aNull, bValue, bNull)
		}
		if comparison == 0 {
			continue
		}
		if term.sort.Direction == enum.SORTDESCENDING {
			comparison = -comparison
		}
		return comparison
	}
	return 0
}

func compareSliceModelToCursor[T core.Model](model *T, terms []sliceCursorTerm, values []decodedSliceCursorValue) int {
	for i, term := range terms {
		var comparison int
		if term.id {
			comparison = compareIDStrings(core.GetID(model), values[i].value.String())
		} else {
			field, isNull := sliceCursorField(model, term)
			comparison = compareSliceCursorValues(field, isNull, values[i].value, values[i].isNull)
		}
		if comparison == 0 {
			continue
		}
		if term.sort.Direction == enum.SORTDESCENDING {
			comparison = -comparison
		}
		return comparison
	}
	return 0
}

func sliceCursorField[T core.Model](model *T, term sliceCursorTerm) (reflect.Value, bool) {
	value := reflect.ValueOf(model)
	if value.Kind() == reflect.Pointer {
		if value.IsNil() {
			return reflect.Value{}, true
		}
		value = value.Elem()
	}
	field := value.FieldByIndex(term.field.index)
	if (field.Kind() == reflect.Pointer || field.Kind() == reflect.Interface) && field.IsNil() {
		return reflect.Value{}, true
	}
	return field, false
}

func compareSliceCursorValues(a reflect.Value, aNull bool, b reflect.Value, bNull bool) int {
	if aNull && bNull {
		return 0
	}
	if aNull {
		return 1
	}
	if bNull {
		return -1
	}
	return compareReflectValues(a, b)
}
