package form_test

import (
	"context"
	"net/http"
	"net/http/httptest"
	"runtime/debug"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/ref"
)

type selfReadModel struct {
	ID    uint
	Name  string
	Color string
	First string
	Last  string
}

// A field callback that reads its own value without validating (ctx.Raw().Get)
// gets the field's current value, and two fields reading each other's raw
// values settle. Both used to resolve the field again, which ran the same
// callback again: a stack overflow that took the whole server down when the
// page rendered.
func TestFieldCallbacksReadingTheirOwnRawValueGetTheCurrentValue(t *testing.T) {
	configureStatefulForms(t)
	// A regression overflows the stack; keep that quick and small.
	previous := debug.SetMaxStack(64 << 20)
	t.Cleanup(func() { debug.SetMaxStack(previous) })

	type M = selfReadModel
	rows := []M{{ID: 1, Name: "Ann", Color: "red", First: "Bo", Last: "Lee"}}
	rawLabel := func(path, prefix string) func(*ctxform.Field[M]) (string, error) {
		return func(ctx *ctxform.Field[M]) (string, error) {
			value, err := ctx.Raw().Get(ref.Path[string](path))
			if err != nil {
				return prefix + " error: " + err.Error(), nil
			}
			return prefix + " " + value, nil
		}
	}
	definition := form.New[M](slicedriver.New(&rows, nil)).ID("self-read").Operation("edit").
		Schema(
			fields.NewInput[M]("Name").LabelFn(rawLabel("Name", "Name:")),
			fields.NewCustom[M]("Color").ComponentFn(func(ctx *ctxform.Field[M]) (templ.Component, error) {
				value, _ := ctx.Raw().Get(ref.Path[string]("Color"))
				return templ.Raw("<p>colour " + value + "</p>"), nil
			}),
			fields.NewInput[M]("First").LabelFn(rawLabel("Last", "Last is")),
			fields.NewInput[M]("Last").LabelFn(rawLabel("First", "First is")),
		)
	resolvable := form.NewFormResolvable("self-read/{id}", definition)
	request := httptest.NewRequest(http.MethodGet, "/self-read/1/form", nil)
	request.SetPathValue("id", "1")
	checkpoint, _ := renderStatefulFormRequest(t, resolvable, request)

	labels := map[string]string{}
	var colour string
	for _, field := range checkpoint.FieldsArr {
		labels[field.GetName()] = field.GetLabel()
		if custom, ok := field.(interface{ Component() templ.Component }); ok && field.GetName() == "Color" {
			var html strings.Builder
			if err := custom.Component().Render(context.Background(), &html); err != nil {
				t.Fatal(err)
			}
			colour = html.String()
		}
	}
	want := map[string]string{"Name": "Name: Ann", "First": "Last is Lee", "Last": "First is Bo"}
	for name, label := range want {
		if labels[name] != label {
			t.Errorf("%s label = %q, want %q", name, labels[name], label)
		}
	}
	if colour != "<p>colour red</p>" {
		t.Errorf("custom component = %q, want the field's own value", colour)
	}
}
