package field

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/routes"
	"github.com/iridiumgo/iridium/core/tools"
)

type BaseFormFieldResolvable[T core.Model] struct {
	*BaseFieldResolvable[T]
	*traits.Actionable
	// ActionRouting is the field's own route, for the fields that answer one
	// (a select's search, a file upload).
	ActionRouting actions.ActionRouting[*ctxForm.Field[T]]
	LiveBool      tools.Resolvable[*ctxForm.Field[T], bool]
	// LiveOnBlurBool sends a live field's change when the user leaves the
	// field instead of while they type.
	LiveOnBlurBool tools.Resolvable[*ctxForm.Field[T], bool]
	DebounceMsInt  tools.Resolvable[*ctxForm.Field[T], uint]
}

func NewBaseFormFieldResolvable[T core.Model](name string) *BaseFormFieldResolvable[T] {
	RegisterBaseFormField[T]()
	bf := &BaseFormFieldResolvable[T]{
		BaseFieldResolvable: NewBaseFieldResolvable[T](name),
		Actionable:          traits.NewActionable(),
		ActionRouting:       *actions.NewActionRouting[*ctxForm.Field[T]](name),
	}
	bf.SlugResolver = routes.DefaultSlugResolver(name)
	bf.adopt()
	return bf
}

// adopt points the field's node at bf.
func (bf *BaseFormFieldResolvable[T]) adopt() {
	bf.base = bf
	bf.actionable = bf.Actionable
}

func (bf *BaseFormFieldResolvable[T]) Resolve(ctx *ctxForm.Field[T]) *BaseFormFieldConcrete {
	return bootstrap.MustResolveConcreteWithContext[*BaseFormFieldResolvable[T], *BaseFormFieldConcrete, *ctxForm.Field[T]](
		ctx, resolvers.BaseFormFieldResolver, bf,
	)
}

// canRunLiveCallback checks to see if the field is able to run a live callback
// This is a check against unwanted request attempting to run live callbacks on fields they shouldn't be able to.
// This could be because the field is disabled, or the live callback is disabled for a particular user, etc.
func (bf *BaseFormFieldResolvable[T]) canRunLiveCallback(ctx *ctxForm.Field[T]) bool {
	isDisabled := bf.DisabledBool.Get(ctx)
	isReadOnly := bf.ReadOnlyBool.Get(ctx)
	isLive := bf.LiveBool.Get(ctx)
	return isLive && !(isDisabled || isReadOnly)
}

func (bf *BaseFormFieldResolvable[T]) Copy() *BaseFormFieldResolvable[T] {
	copied := &BaseFormFieldResolvable[T]{
		BaseFieldResolvable: bf.BaseFieldResolvable.Copy(),
		LiveBool:            bf.LiveBool,
		LiveOnBlurBool:      bf.LiveOnBlurBool,
		DebounceMsInt:       bf.DebounceMsInt,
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
