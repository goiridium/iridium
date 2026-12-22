package ctxform

import (
	"reflect"
	"testing"

	"github.com/goiridium/iridium/core/ref"
)

type detachedModel struct {
	ID   uint
	Name string
}

// A Field context built outside a form lifecycle (an app unit-testing a
// callback) has no state accessors: Get and Set panicked with a nil function
// call, while Fail and Halt are safe there. They now return an error.
func TestDetachedFieldContextReturnsErrors(t *testing.T) {
	ctx := &Field[detachedModel]{}
	name := ref.Of(func(m *detachedModel) *string { return &m.Name })
	calls := map[string]func() error{
		"Get":           func() error { _, err := ctx.Get(ref.Path[string]("Name")); return err },
		"Raw Get":       func() error { _, err := ctx.Raw().Get(ref.Path[string]("Name")); return err },
		"Get by ref":    func() error { _, err := ctx.Get(name); return err },
		"Set":           func() error { return ctx.Set(ref.Path[string]("Name"), "x") },
		"Set a slice":   func() error { return ctx.Set(ref.Path[[]string]("Name"), []string{"x"}) },
		"Set by ref":    func() error { return ctx.Set(name, "x") },
		"PathOf":        func() error { _, err := ctx.PathOf("Name"); return err },
		"Rule Get":      func() error { _, err := ctx.Rule().Get("Name"); return err },
		"Rule GetArr":   func() error { _, err := ctx.Rule().GetArr("Name"); return err },
		"Rule GetValue": func() error { _, err := ctx.Rule().GetValue("Name", reflect.TypeFor[int]()); return err },
	}
	for name, call := range calls {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if r := recover(); r != nil {
					t.Fatalf("%s panicked: %v", name, r)
				}
			}()
			if err := call(); err == nil {
				t.Fatalf("%s on a detached context returned no error", name)
			}
		})
	}
}
