package form

import (
	"fmt"
	"reflect"
	"slices"

	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/fieldutil"
	"github.com/goiridium/iridium/core/formstate"
)

// uniqueParameter seals the answer a Unique field's value was given with the
// draft.
const uniqueParameter = "unique"

// takenByAnother reports whether a record other than the form's own has value
// in the field at path. holders asks the form's driver for the ones that do.
//
// It asks once per value. The answer stays with the draft, so a live update of
// another field neither asks again nor loses the field's error; a save starts
// without the answers and asks for every field.
func (flm *formLifecycle) takenByAnother(path, value string, holders ctxform.HoldersFunc) (bool, error) {
	if flm.uniqueAnswers == nil {
		flm.uniqueAnswers = map[string]string{}
		if !flm.submitting {
			for _, item := range flm.State.SubmissionContract().Fields {
				flm.uniqueAnswers[item.Path] = item.Parameters[uniqueParameter]
			}
		}
	}
	fingerprint := formstate.BrowserFingerprint([]string{value})
	free, taken := "free "+fingerprint, "taken "+fingerprint
	if answer := flm.uniqueAnswers[path]; answer == free || answer == taken {
		return answer == taken, nil
	}

	modelField, ok := fieldutil.ModelField(flm.FormCtx.ModelType, path)
	if !ok {
		return false, fmt.Errorf("%s has no field %s to look for the value in", flm.FormCtx.ModelType, path)
	}
	own, err := flm.ownRecordIDs()
	if err != nil {
		return false, err
	}
	ids, err := holders(driver.Filter{Name: modelField.Name, Values: []string{value}, Exact: true})
	if err != nil {
		return false, err
	}
	answer := free
	if slices.ContainsFunc(ids, func(id string) bool { return id == "" || !slices.Contains(own, id) }) {
		answer = taken
	}
	flm.uniqueAnswers[path] = answer
	return answer == taken, nil
}

// ownRecordIDs are the IDs the record the form edits goes by: the one its route
// names, and that of the record it loaded, which may be written differently
// ("07") or, with FillModel, not be in the route. A form that creates has none.
func (flm *formLifecycle) ownRecordIDs() ([]string, error) {
	if *flm.FormCtx.CreatesRecord {
		return nil, nil
	}
	record, err := flm.FormCtx.Record()
	if err != nil {
		return nil, err
	}
	return []string{*flm.FormCtx.TargetID, core.GetIDOf(record)}, nil
}

// checkUniqueFields panics for a field whose Unique has nothing to look for
// other records with, so the app doesn't start instead of failing each save.
func checkUniqueFields[T core.Model](fd *FormDefinitionResolvable[T]) {
	if fd == nil {
		return
	}
	columns, _ := fd.ModelDriver.StaticValue.(driver.IColumnChecker)
	refuseUncheckable(schemaNodes(fd), reflect.TypeFor[T](), fd.ModelDriver.IsSet(), columns, false)
}

// schemaNodes are the nodes of the fields at the top of the form's schema.
func schemaNodes[T core.Model](fd *FormDefinitionResolvable[T]) []*field.FieldNode {
	if fd == nil {
		return nil
	}
	nodes := make([]*field.FieldNode, len(fd.schemaFields))
	for i, f := range fd.schemaFields {
		nodes[i] = f.FieldNode()
	}
	return nodes
}

func refuseUncheckable(nodes []*field.FieldNode, model reflect.Type, hasDriver bool, columns driver.IColumnChecker, inRows bool) {
	for _, node := range nodes {
		if node.IsUnique() {
			if problem := uniqueProblem(node, model, hasDriver, columns, inRows); problem != "" {
				panic(fmt.Sprintf("form field %q can't be Unique: %s. Check the value with ValidateFn instead.", node.Name, problem))
			}
		}
		refuseUncheckable(node.Children(), model, hasDriver, columns, inRows || node.IsDataShaping())
	}
}

// uniqueProblem says why the field's value can't be looked for among the
// records of the form's driver, or returns "".
func uniqueProblem(node *field.FieldNode, model reflect.Type, hasDriver bool, columns driver.IColumnChecker, inRows bool) string {
	if inRows {
		return "a repeater's rows are not records of the form's driver"
	}
	modelField, ok := fieldutil.ModelField(model, node.Name)
	switch {
	case !ok:
		return fmt.Sprintf("%s has no field of that name to look for the value in", model)
	case node.HoldsSeveral():
		return "it holds several values"
	case !holdsComparableValue(modelField.Type):
		return fmt.Sprintf("%s.%s is %s, not a text, a number or a bool", model, modelField.Name, modelField.Type)
	case !hasDriver:
		return "the form has no driver to look for other records with"
	}
	if columns != nil {
		if err := columns.CheckColumn(modelField.Name); err != nil {
			return err.Error()
		}
	}
	return ""
}

// holdsComparableValue reports whether the default filter (driver.Filter) can
// compare a model field of type t: one text, number or bool, or what a
// driver.Valuer stores as one.
func holdsComparableValue(t reflect.Type) bool {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	switch t.Kind() {
	case reflect.String, reflect.Bool, reflect.Float32, reflect.Float64,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		return true
	}
	return t.Implements(valuerType) || reflect.PointerTo(t).Implements(valuerType)
}
