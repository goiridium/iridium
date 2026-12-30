package field

import (
	"fmt"
	"reflect"
	"slices"
	"strings"
	"time"

	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/types"
)

// stateTypeUse is a typed callback's builder and the type its state is read
// as.
type stateTypeUse struct {
	builder string
	state   reflect.Type
}

// stateTypes are what a field's typed callbacks ask of it, checked when the
// field is placed in a form (CheckStateTypes).
type stateTypes struct {
	// model is the form's model type.
	model reflect.Type
	// holds are the kinds of value the field itself holds, besides text: a
	// bool for a switch, a number for a number input, a time for a time field.
	holds []reflect.Type
	// uses are the typed callbacks set on the field.
	uses []stateTypeUse
	// many marks a field that holds several values: a Multiple select, a
	// Range time field.
	many bool
}

// HoldsState records that the field holds values of t's kind, so a typed
// callback may read its state as one: a switch holds a bool, a number input
// a number.
func (n *FieldNode) HoldsState(t reflect.Type) {
	n.state.holds = append(n.state.holds, t)
}

// HoldsBool, HoldsNumber and HoldsTime are HoldsState for a switch, a
// number input or range, and a time field.
func (n *FieldNode) HoldsBool()   { n.HoldsState(reflect.TypeFor[bool]()) }
func (n *FieldNode) HoldsNumber() { n.HoldsState(reflect.TypeFor[float64]()) }
func (n *FieldNode) HoldsTime()   { n.HoldsState(reflect.TypeFor[time.Time]()) }

// HoldsMany records that the field holds several values, so a typed callback
// must read them all, as a list.
func (n *FieldNode) HoldsMany() { n.state.many = true }

// HoldsSeveral reports whether the field holds several values (HoldsMany).
func (n *FieldNode) HoldsSeveral() bool { return n.state.many }

// NoteStateType records that builder set a typed callback whose state is read
// as an S on a field of a T form. CheckStateTypes reports a type the field
// can't hold.
func NoteStateType[T core.Model, S types.Value](n *FieldNode, builder string) {
	n.state.model = reflect.TypeFor[T]()
	n.state.uses = append(n.state.uses, stateTypeUse{builder: builder, state: reflect.TypeFor[S]()})
}

// CheckStateTypes panics when a typed callback of the field, or of a field
// beneath it, reads the state as a type the field can't hold: an int on a
// text input whose model field is a string. A typed callback names its state
// type itself, so nothing checks it when the app is compiled; a form's Schema
// checks it when the form is built.
//
// A callback may always read the state as text (a string, a []string), or as
// a kind the field holds. Any other type must be the kind of the field's
// model field, which column looks up by the field's name; a field in a
// repeater's rows, on a relationship, or with no model field of its name is
// not checked against one.
func (n *FieldNode) CheckStateTypes(column func(model reflect.Type, name string) (reflect.Type, bool)) {
	n.checkStateTypes(column, false)
}

func (n *FieldNode) checkStateTypes(column func(model reflect.Type, name string) (reflect.Type, bool), inRows bool) {
	for _, use := range n.state.uses {
		if n.state.many && use.state.Kind() != reflect.Slice {
			panic(fmt.Sprintf(
				"form field %q: the callback given to %s reads its state as one %s, but the field holds several values. "+
					"Read them all with %s and a []%s.",
				n.Name, use.builder, use.state, strings.TrimSuffix(use.builder, "As")+"As", use.state,
			))
		}
		kind := stateKind(use.state)
		if kind == textState || slices.ContainsFunc(n.state.holds, func(t reflect.Type) bool { return stateKind(t) == kind }) {
			continue
		}
		if inRows || n.RelationshipObj.Name != "" || column == nil || n.state.model == nil {
			continue
		}
		modelField, found := column(n.state.model, n.Name)
		if !found {
			continue
		}
		if held := stateKind(modelField); held != otherState && held != kind {
			holds := []string{held.String()}
			for _, t := range n.state.holds {
				if name := stateKind(t).String(); !slices.Contains(holds, name) {
					holds = append(holds, name)
				}
			}
			panic(fmt.Sprintf(
				"form field %q: the callback given to %s reads its state as %s, but the field holds %s (%s.%s is %s). "+
					"Read the state as %s, a string or a []string; an input that holds a number says so with Number, Integer or Float.",
				n.Name, use.builder, use.state, strings.Join(holds, " or "), n.state.model, n.Name, modelField,
				strings.Join(holds, " or "),
			))
		}
	}
	for _, child := range n.children {
		child.checkStateTypes(column, inRows || n.dataShaping)
	}
}

// stateKindOf is the kind of value a state type reads: its element's, for a
// pointer or a list.
type stateKindOf uint8

const (
	otherState stateKindOf = iota
	textState
	boolState
	numberState
	timeState
)

func (k stateKindOf) String() string {
	switch k {
	case textState:
		return "text"
	case boolState:
		return "a bool"
	case numberState:
		return "a number"
	case timeState:
		return "a time"
	}
	return "another type"
}

func stateKind(t reflect.Type) stateKindOf {
	for t.Kind() == reflect.Pointer || t.Kind() == reflect.Slice || t.Kind() == reflect.Array {
		t = t.Elem()
	}
	if t == reflect.TypeFor[time.Time]() {
		return timeState
	}
	switch t.Kind() {
	case reflect.String:
		return textState
	case reflect.Bool:
		return boolState
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return numberState
	}
	return otherState
}
