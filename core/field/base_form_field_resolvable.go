package field

import (
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/context/ctxDriver"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/routes"
	"github.com/iridiumgo/iridium/core/tools"
)

type BaseFormFieldResolvable[T core.Model] struct {
	*BaseFieldResolvable[T]
	*traits.Actionable
	actions.ActionRouting[*ctxForm.Field[T]]
	SlugResolver  routes.SlugResolver
	LiveBool      tools.Resolvable[*ctxForm.Field[T], bool]
	// LiveOnBlurBool sends a live field's change when the user leaves the
	// field instead of while they type.
	LiveOnBlurBool tools.Resolvable[*ctxForm.Field[T], bool]
	DebounceMsInt  tools.Resolvable[*ctxForm.Field[T], uint]
	ModelDriver   driver.Resolvable[*ctxDriver.Resolve, T]
}

func NewBaseFormFieldResolvable[T core.Model](name string) *BaseFormFieldResolvable[T] {
	RegisterBaseFormField[T]()
	return &BaseFormFieldResolvable[T]{
		BaseFieldResolvable: NewBaseFieldResolvable[T](name),
		SlugResolver:        routes.DefaultSlugResolver(name),
		Actionable:          traits.NewActionable(),
		ActionRouting:       *actions.NewActionRouting[*ctxForm.Field[T]](name),
	}
}

func (bf *BaseFormFieldResolvable[T]) GetActionable() *traits.Actionable {
	return bf.Actionable
}

func (bf *BaseFormFieldResolvable[T]) Resolve(ctx *ctxForm.Field[T]) *BaseFormFieldConcrete {
	return bootstrap.MustResolveConcreteWithContext[*BaseFormFieldResolvable[T], *BaseFormFieldConcrete, *ctxForm.Field[T]](
		ctx, resolvers.BaseFormFieldResolver, bf,
	)
}

func (bf *BaseFormFieldResolvable[T]) SetFormRoute(fn routes.SlugResolver) {
	bf.SlugResolver = fn
}

// CanRunLiveCallback checks to see if the field is able to run a live callback
// This is a check against unwanted request attempting to run live callbacks on fields they shouldn't be able to.
// This could be because the field is disabled, or the live callback is disabled for a particular user, etc.
func (bf *BaseFormFieldResolvable[T]) CanRunLiveCallback(ctx *ctxForm.Field[T]) bool {
	isDisabled := bf.DisabledBool.Get(ctx)
	isReadOnly := bf.ReadOnlyBool.Get(ctx)
	isLive := bf.LiveBool.Get(ctx)
	return isLive && !(isDisabled || isReadOnly)
}

func (bf *BaseFormFieldResolvable[T]) SetModelDriver(dFn driver.Resolvable[*ctxDriver.Resolve, T]) {
	bf.ModelDriver = dFn
}

func (bf *BaseFormFieldResolvable[T]) Copy() *BaseFormFieldResolvable[T] {
	return &BaseFormFieldResolvable[T]{
		BaseFieldResolvable: bf.BaseFieldResolvable.Copy(),
		SlugResolver:        bf.SlugResolver,
		LiveBool:            bf.LiveBool,
		LiveOnBlurBool:      bf.LiveOnBlurBool,
		DebounceMsInt:       bf.DebounceMsInt,
		ModelDriver:         bf.ModelDriver,
		// Action state must be rebuilt because its callbacks refer to the
		// resolvable instance being copied.
		Actionable:    traits.NewActionable(),
		ActionRouting: *bf.ActionRouting.DeepCopy(),
	}
}
