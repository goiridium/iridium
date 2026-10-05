package ctxForm

import "testing"

type detachedModel struct {
	ID   uint
	Name string
}

// A Field context built outside a form lifecycle (an app unit-testing a
// callback) has no state accessors: Get and Set panicked with a nil function
// call, while Fail and Halt are safe there. They now return an error.
func TestDetachedFieldContextReturnsErrors(t *testing.T) {
	ctx := &Field[detachedModel]{}
	calls := map[string]func() error{
		"Get":       func() error { _, err := ctx.Get("Name"); return err },
		"GetArr":    func() error { _, err := ctx.GetArr("Name"); return err },
		"GetRaw":    func() error { _, err := ctx.GetRaw("Name"); return err },
		"GetRawArr": func() error { _, err := ctx.GetRawArr("Name"); return err },
		"Set":       func() error { return ctx.Set("Name", "x") },
		"SetArr":    func() error { return ctx.SetArr("Name", []string{"x"}) },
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
