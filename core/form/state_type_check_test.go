package form_test

import (
	"strings"
	"testing"
	"time"

	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/components"
	"github.com/goiridium/iridium/core/field/layout"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/form"
)

type stateTypeLine struct {
	Name string
}

type stateTypeModel struct {
	ID     uint
	Name   string
	Age    int
	Active bool
	Born   time.Time
	Lines  []stateTypeLine
}

type stateTypeCtx = ctxForm.Field[stateTypeModel]

// A typed callback names the type its state is read as, so the compiler no
// longer checks it against the field. A form's Schema refuses a type the
// field can't hold while the form is built: an int callback on a text input
// whose model field is a string used to fail on the first request that ran
// it.
func TestSchemaRefusesATypedCallbackItsFieldCantHold(t *testing.T) {
	type M = stateTypeModel
	intState := func(state int, _ *stateTypeCtx) (int, error) { return state, nil }
	for name, tc := range map[string]struct {
		field   func() field.IFormFieldResolvable[M]
		refused string
	}{
		"an int on a text field": {
			field: func() field.IFormFieldResolvable[M] {
				return components.NewInputResolvable[M]("Name").AfterStateUpdatedAs(intState)
			},
			refused: `form field "Name": the callback given to AfterStateUpdatedAs reads its state as int, but the field holds text`,
		},
		"an int default on a text field": {
			field: func() field.IFormFieldResolvable[M] {
				return components.NewInputResolvable[M]("Name").DefaultValueAs(3)
			},
			refused: `the callback given to DefaultValueAs reads its state as int`,
		},
		"an int on a switch": {
			field: func() field.IFormFieldResolvable[M] {
				return components.NewSwitchResolvable[M]("Active").AfterStateUpdatedAs(intState)
			},
			refused: `but the field holds a bool`,
		},
		"an int on a text field inside a grid": {
			field: func() field.IFormFieldResolvable[M] {
				return layout.NewGridResolvable[M]("grid").Schema(components.NewInputResolvable[M]("Name").AfterStateUpdatedAs(intState))
			},
			refused: `form field "Name"`,
		},
		"an int on a text field made a number input": {
			field: func() field.IFormFieldResolvable[M] {
				return components.NewInputResolvable[M]("Name").Integer().AfterStateUpdatedAs(intState)
			},
		},
		"an int set before Integer": {
			field: func() field.IFormFieldResolvable[M] {
				return components.NewInputResolvable[M]("Name").AfterStateUpdatedAs(intState).Integer()
			},
		},
		"an int on a text input whose model field is an int": {
			field: func() field.IFormFieldResolvable[M] {
				return components.NewInputResolvable[M]("Age").AfterStateUpdatedAs(intState)
			},
		},
		"a float on an int model field": {
			field: func() field.IFormFieldResolvable[M] {
				return components.NewInputResolvable[M]("Age").DefaultValueAs(1.5)
			},
		},
		"text on anything": {
			field: func() field.IFormFieldResolvable[M] {
				return components.NewSwitchResolvable[M]("Active").AfterStateUpdatedAs(func(state string, _ *stateTypeCtx) (string, error) { return state, nil })
			},
		},
		"every selection of a multi-select": {
			field: func() field.IFormFieldResolvable[M] {
				return components.NewSelectResolvable[M]("Name").Multiple().DefaultValueAs([]string{"a", "b"})
			},
		},
		"one value read from a multi-select": {
			field: func() field.IFormFieldResolvable[M] {
				return components.NewSelectResolvable[M]("Name").Multiple().DefaultValue("a")
			},
			refused: `the callback given to DefaultValue reads its state as one string, but the field holds several values. Read them all with DefaultValueAs and a []string`,
		},
		"one time read from a range, set before Range": {
			field: func() field.IFormFieldResolvable[M] {
				return components.NewTimeResolvable[M]("Born").DefaultValue(time.Now()).Range()
			},
			refused: `Read them all with DefaultValueAs and a []time.Time`,
		},
		"every time of a range": {
			field: func() field.IFormFieldResolvable[M] {
				return components.NewTimeResolvable[M]("Born").Range().DefaultValueAs([]time.Time{time.Now()})
			},
		},
		"a bool on a switch": {
			field: func() field.IFormFieldResolvable[M] {
				return components.NewSwitchResolvable[M]("Active").DefaultValue(true)
			},
		},
		"a time on a time field": {
			field: func() field.IFormFieldResolvable[M] {
				return components.NewTimeResolvable[M]("Born").DefaultValue(time.Now())
			},
		},
		"a field with no model field of its name": {
			field: func() field.IFormFieldResolvable[M] {
				return components.NewInputResolvable[M]("Virtual").AfterStateUpdatedAs(intState)
			},
		},
		"a field in a repeater's rows": {
			field: func() field.IFormFieldResolvable[M] {
				return repeater.NewRepeaterResolvable[M]("Lines").Schema(components.NewInputResolvable[M]("Name").AfterStateUpdatedAs(intState))
			},
		},
	} {
		t.Run(name, func(t *testing.T) {
			var panicked string
			func() {
				defer func() {
					if r := recover(); r != nil {
						panicked, _ = r.(string)
						if panicked == "" {
							panic(r)
						}
					}
				}()
				form.NewForm[M](nil).Schema(tc.field())
			}()
			switch {
			case tc.refused == "" && panicked != "":
				t.Fatalf("Schema refused the field: %s", panicked)
			case tc.refused != "" && !strings.Contains(panicked, tc.refused):
				t.Fatalf("Schema should refuse the field with %q, got %q", tc.refused, panicked)
			}
		})
	}
}
