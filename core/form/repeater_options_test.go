package form_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/ref"
	"github.com/goiridium/iridium/network/wrapper"
)

type repeaterOptionsModel struct {
	ID     uint
	Title  string
	Lines  []struct{ Text string }
	Labels []collections.Pair[string, string]
}

// The options of a repeater and of a key-value field ran again for each of
// their rows, from inside the row. One that read a field beside the repeater
// found none there, and the page failed as soon as the record had a row.
func TestRepeaterOptionsReadTheFieldsBesideTheRepeater(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[repeaterOptionsModel]()
	viewdefaults.RegisterDefaultViews()

	for _, title := range []string{"yes", "no"} {
		t.Run(title, func(t *testing.T) {
			says := func(want string) func(*ctxform.Field[repeaterOptionsModel]) (bool, error) {
				return func(ctx *ctxform.Field[repeaterOptionsModel]) (bool, error) {
					got, err := ctx.Raw().Get(ref.Path[string]("Title"))
					return got == want, err
				}
			}
			yes := says("yes")
			rows := []repeaterOptionsModel{{ID: 1, Title: title, Lines: []struct{ Text string }{{Text: "one"}}, Labels: []collections.Pair[string, string]{{Key: "a", Value: "b"}}}}
			definition := form.New[repeaterOptionsModel](slicedriver.New(&rows, nil)).ID("ro").Operation("edit").Schema(
				fields.NewInput[repeaterOptionsModel]("Title"),
				repeater.NewRepeater[repeaterOptionsModel]("Lines").
					ReorderableFn(yes).DeletableFn(yes).DuplicableFn(yes).CollapsibleFn(yes).DisabledFn(says("never")).
					Schema(fields.NewInput[repeaterOptionsModel]("Text")),
				repeater.NewKeyValue[repeaterOptionsModel]("Labels").DeletableFn(yes).ReorderableFn(yes).DisabledFn(says("no")),
			)
			resolvable := form.NewFormResolvable("ro/{id}", definition)
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(http.NewServeMux()))
			request := httptest.NewRequest(http.MethodGet, "/ro/1/form", nil)
			request.SetPathValue("id", "1")
			checkpoint, _ := renderStatefulFormRequest(t, resolvable, request)

			want := title == "yes"
			row := checkpoint.FieldsArr[1].(*repeater.RepeaterConcrete).Fields[0].(*repeater.RepeaterCardConcrete)
			for option, on := range map[string]bool{"reorder": row.ReorderableBool, "remove": row.DeletableBool, "duplicate": row.DuplicableBool, "collapse": row.CollapsibleBool} {
				if on != want {
					t.Errorf("the repeater's row offers %s: %v, want %v", option, on, want)
				}
			}
			label := checkpoint.FieldsArr[2].(*repeater.KeyValueConcrete).Fields[0].(*repeater.RepeaterCardConcrete)
			if label.DeletableBool != want || label.ReorderableBool != want || label.Fields[0].IsDisabled() == want {
				t.Errorf("the key-value row: remove %v, reorder %v, disabled %v; want %v, %v, %v", label.DeletableBool, label.ReorderableBool, label.Fields[0].IsDisabled(), want, want, !want)
			}
		})
	}
}
