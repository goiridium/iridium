package field

import (
	"testing"

	"github.com/goiridium/iridium/bootstrap"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core/context/ctxForm"
)

type layoutWithoutBaseModel struct{ ID uint }

// The layout resolver dereferenced its base field's Must* result, which is
// nil when that resolution fails, so the failure panicked instead of
// reaching the caller as an error (and the inline rendering error).
func TestLayoutResolverReturnsItsBaseFieldError(t *testing.T) {
	RegisterBaseFormFieldLayoutResolvers[layoutWithoutBaseModel]()
	layout := &BaseFormFieldLayoutResolvable[layoutWithoutBaseModel]{
		BaseFormFieldResolvable: &BaseFormFieldResolvable[layoutWithoutBaseModel]{},
	}

	var err error
	func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				t.Fatalf("resolving a layout whose base field can't resolve panicked: %v", recovered)
			}
		}()
		_, err = bootstrap.ResolveConcreteWithContext[*BaseFormFieldLayoutResolvable[layoutWithoutBaseModel], *BaseFormFieldLayoutConcrete, *ctxForm.Field[layoutWithoutBaseModel]](
			&ctxForm.Field[layoutWithoutBaseModel]{}, resolvers.BaseFormFieldLayoutResolver, layout,
		)
	}()
	if err == nil {
		t.Fatal("no error for a layout whose base field can't resolve")
	}
}
