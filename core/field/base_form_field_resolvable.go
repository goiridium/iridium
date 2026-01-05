package field

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/routes"
	"github.com/iridiumgo/iridium/core/util"
)

type BaseFormFieldResolvable[T core.Model] struct {
	*BaseFieldResolvable[T]
	*traits.Actionable
	actions.ActionRouting[*ctxPage.FieldContext[T]]
	SlugResolver  routes.SlugResolver
	LiveBool      util.Resolvable[*ctxPage.FieldContext[T], bool]
	DebounceMsInt util.Resolvable[*ctxPage.FieldContext[T], uint]
	ModelDriver   driver.IDriver[T]
}

func NewBaseFormFieldResolvable[T core.Model](name string) *BaseFormFieldResolvable[T] {
	return &BaseFormFieldResolvable[T]{
		BaseFieldResolvable: NewBaseFieldResolvable[T](name),
		SlugResolver:        routes.DefaultSlugResolver(name),
		Actionable:          traits.NewActionable(),
		ActionRouting:       *actions.NewActionRouting[*ctxPage.FieldContext[T]](name),
		DebounceMsInt:       util.Resolvable[*ctxPage.FieldContext[T], uint]{IsStatic: true, StaticValue: 500},
	}
}

func (bf *BaseFormFieldResolvable[T]) GetActionable() *traits.Actionable {
	return bf.Actionable
}

func (bf *BaseFormFieldResolvable[T]) Resolve(ctx *ctxPage.FieldContext[T]) *BaseFormFieldConcrete {
	return bootstrap.MustResolveConcreteWithContext[*BaseFormFieldResolvable[T], *BaseFormFieldConcrete, *ctxPage.FieldContext[T]](
		ctx, resolvers.BaseFormFieldResolver, bf,
	)
}

func (bf *BaseFormFieldResolvable[T]) ISetFormRoute(fn func(r *http.Request) (string, error)) {
	bf.SlugResolver = fn
}

// CanRunLiveCallback checks to see if the field is able to run a live callback
// This is a check against unwanted request attempting to run live callbacks on fields they shouldn't be able to.
// This could be because the field is disabled, or the live callback is disabled for a particular user, etc.
func (bf *BaseFormFieldResolvable[T]) CanRunLiveCallback(ctx *ctxPage.FieldContext[T]) bool {
	isDisabled := bf.DisabledBool.Get(ctx)
	isReadOnly := bf.ReadOnlyBool.Get(ctx)
	isLive := bf.LiveBool.Get(ctx)
	return isLive && !(isDisabled || isReadOnly)
}

func (bf *BaseFormFieldResolvable[T]) ISetModelDriver(driver driver.IDriver[T]) {
	bf.ModelDriver = driver
}

func (bf *BaseFormFieldResolvable[T]) Copy() *BaseFormFieldResolvable[T] {
	return &BaseFormFieldResolvable[T]{
		BaseFieldResolvable: bf.BaseFieldResolvable.Copy(),
		SlugResolver:        bf.SlugResolver,
		LiveBool:            bf.LiveBool,
		DebounceMsInt:       bf.DebounceMsInt,
		// This needs to be manually copied in your component of choice
		// That way the reference in the callback can be updated properly. Can't just copy the method since
		// it refers to the previous ptr
		Actionable:    traits.NewActionable(),
		ActionRouting: *actions.NewActionRouting[*ctxPage.FieldContext[T]](bf.Name),
	}
}
