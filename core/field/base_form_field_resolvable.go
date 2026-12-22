package field

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/action/traits"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/ref"
	"github.com/goiridium/iridium/core/routes"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/internal/refkey"
	"github.com/goiridium/iridium/internal/registry"
)

type BaseFormFieldResolvable[T core.Model] struct {
	*BaseFieldResolvable[T]
	*traits.Actionable
	// ActionRouting is the field's own route, for the fields that answer one
	// (a select's search, a file upload).
	ActionRouting actions.ActionRouting[*ctxform.Field[T]]
	formFieldOptions[*ctxform.Field[T]]
}

// NewBaseFormFieldResolvable returns the base of a form field named key, a
// string or a ref.Ref to its model field.
func NewBaseFormFieldResolvable[T core.Model, K ref.Key](key K) *BaseFormFieldResolvable[T] {
	owner := refkey.Owner(key)
	name := refkey.FormPath(owner, string(key))
	RegisterBaseFormField[T]()
	bf := &BaseFormFieldResolvable[T]{
		BaseFieldResolvable: NewBaseFieldResolvable[T](name),
		Actionable:          traits.NewActionable(),
		ActionRouting:       *actions.NewActionRouting[*ctxform.Field[T]](name),
	}
	bf.SlugResolver = routes.DefaultSlugResolver(name)
	if owner != nil {
		bf.owner, bf.goPath = owner, string(key)
	}
	bf.adopt()
	return bf
}

// adopt points the field's node at bf.
func (bf *BaseFormFieldResolvable[T]) adopt() {
	bf.base = bf
	bf.actionable = bf.Actionable
	bf.formOpts = &bf.formFieldOptions
}

func (bf *BaseFormFieldResolvable[T]) Resolve(ctx *ctxform.Field[T]) *BaseFormFieldConcrete {
	return registry.MustResolveConcreteWithContext[*BaseFormFieldResolvable[T], *BaseFormFieldConcrete, *ctxform.Field[T]](
		ctx, resolvers.BaseFormFieldResolver, bf,
	)
}

func (bf *BaseFormFieldResolvable[T]) Copy() *BaseFormFieldResolvable[T] {
	copied := &BaseFormFieldResolvable[T]{
		BaseFieldResolvable: bf.BaseFieldResolvable.Copy(),
		formFieldOptions:    bf.formFieldOptions,
		// Action state must be rebuilt because its callbacks refer to the
		// resolvable instance being copied.
		Actionable:    traits.NewActionable(),
		ActionRouting: *bf.ActionRouting.DeepCopy(),
	}
	copied.adopt()
	return copied
}

// FormBase returns the base every form field embeds, or nil for a field
// that embeds none.
func FormBase[T core.Model](f IFormFieldResolvable[T]) *BaseFormFieldResolvable[T] {
	base, _ := f.FieldNode().base.(*BaseFormFieldResolvable[T])
	return base
}

// Disable disables a field, as its Disabled builder does.
func Disable[T core.Model](f IFormFieldResolvable[T]) {
	if base := FormBase(f); base != nil {
		tools.SetFieldValue(&base.DisabledBool, true)
	}
}
