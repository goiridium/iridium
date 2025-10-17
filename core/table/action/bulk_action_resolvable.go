package action

import (
	"net/http"

	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/blocks"
	"github.com/iridiumgo/iridium/core/blocks/config"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/util"
)

type BulkActionResolvable[T any] struct {
	*traits.Actionable
	actions.ActionRouting[*context.TableBulkActionContext[T]]
	ButtonObj                blocks.ButtonResolvable[*context.TableContext[T]]
	HiddenBool               util.Resolvable[*context.TableContext[T], bool]
	RequiresConfirmationBool util.Resolvable[*context.TableContext[T], bool]
	ConfirmationMsgStr       util.Resolvable[*context.TableContext[T], string]
	ConfirmationTitleStr     util.Resolvable[*context.TableContext[T], string]
	DisabledBool             util.Resolvable[*context.TableContext[T], bool]
	Driver                   driver.IDriver[T]
}

func NewBulkActionResolvable[T any](name string) *BulkActionResolvable[T] {
	bar := &BulkActionResolvable[T]{
		Actionable:    traits.NewCarrier(),
		ActionRouting: *actions.NewActionRouting[*context.TableBulkActionContext[T]](name),
		ButtonObj:     *blocks.NewButtonResolvable[*context.TableContext[T]](name),
	}
	return bar
}

// Local

func (rar *BulkActionResolvable[T]) SetDriver(driver driver.IDriver[T]) *BulkActionResolvable[T] {
	rar.Driver = driver
	return rar
}

// Button

func (br *BulkActionResolvable[Context]) Label(label string) *BulkActionResolvable[Context] {
	util.SetFieldValue(&br.ButtonObj.LabelStr, label)
	return br
}

func (br *BulkActionResolvable[Context]) LabelFn(label func(ctx Context) string) *BulkActionResolvable[Context] {
	util.SetFieldValue(&br.ButtonObj.LabelStr, label)
	return br
}

func (br *BulkActionResolvable[Context]) Icon(icon *icon.Icon) *BulkActionResolvable[Context] {
	util.SetFieldValue(&br.ButtonObj.IconObj, icon)
	return br
}

func (br *BulkActionResolvable[Context]) IconFn(icon func(ctx Context) *icon.Icon) *BulkActionResolvable[Context] {
	util.SetFieldValue(&br.ButtonObj.IconObj, icon)
	return br
}

func (br *BulkActionResolvable[Context]) Style(style config.ButtonStyle) *BulkActionResolvable[Context] {
	util.SetFieldValue(&br.ButtonObj.StyleStr, style)
	return br
}

func (br *BulkActionResolvable[Context]) StyleFn(style func(ctx Context) config.ButtonStyle) *BulkActionResolvable[Context] {
	util.SetFieldValue(&br.ButtonObj.StyleStr, style)
	return br
}

func (br *BulkActionResolvable[Context]) Size(size config.ButtonSize) *BulkActionResolvable[Context] {
	util.SetFieldValue(&br.ButtonObj.SizeStr, size)
	return br
}

func (br *BulkActionResolvable[Context]) SizeFn(size func(ctx Context) config.ButtonSize) *BulkActionResolvable[Context] {
	util.SetFieldValue(&br.ButtonObj.SizeStr, size)
	return br
}

func (br *BulkActionResolvable[T]) Disabled() *BulkActionResolvable[T] {
	util.SetFieldValue(&br.ButtonObj.DisabledBool, true)
	return br
}

func (br *BulkActionResolvable[T]) DisabledFn(disabled func(ctx *context.TableContext[T]) bool) *BulkActionResolvable[T] {
	util.SetFieldValue(&br.ButtonObj.DisabledBool, disabled)
	return br
}

// Inherited

func (rar *BulkActionResolvable[T]) Callback(fn func(ctx *context.TableBulkActionContext[T])) *BulkActionResolvable[T] {
	rar.CallbackFn = fn
	rar.Actionable.Register(
		"/table/bulk-actions/"+rar.GetName(),
		func(route string) {
			rar.SlugStr = route
			bootstrap.RegisterAction[*BulkActionResolvable[T], *context.TableBulkActionContext[T]](
				route,
				rar.CallbackFn,
				rar,
			)
			bootstrap.RegisterActionContextFactory[*BulkActionResolvable[T], *context.TableBulkActionContext[T]](
				route,
				func(w http.ResponseWriter, r *http.Request, v *BulkActionResolvable[T]) (*context.TableBulkActionContext[T], error) {
					if v.Driver == nil {
						logger.Assert("Driver not set for Row Action")
						return nil, nil
					}
					ids := r.Form["ids"]
					//model, err := driver.GetModelFromRequest[T](r, v.Driver)
					var models []T = make([]T, 0)
					for _, id := range ids {
						model, err := v.Driver.FindByID(id)
						if err != nil {
							logger.Assert("Could not bind model from request for Row Action")
							return nil, err
						}
						models = append(models, *model)
					}

					//if err != nil {
					//	logger.Assert("Could not bind model from request for Row Action")
					//	return nil, err
					//}
					return &context.TableBulkActionContext[T]{
						Context: context.NewContext(r, w),
						Models:  models,
					}, nil
				},
			)
		},
	)
	return rar
}

func (rar *BulkActionResolvable[T]) Resolve(ctx *context.TableContext[T]) *BulkActionConcrete[T] {
	return bootstrap.MustResolveConcreteWithContext[*BulkActionResolvable[T], *BulkActionConcrete[T], *context.TableContext[T]](
		ctx, resolvers.BulkActionResolver, rar,
	)
}

func (rar *BulkActionResolvable[T]) ResolveRaw(httpWriter http.ResponseWriter, httpRequest *http.Request) *BulkActionConcrete[T] {
	return bootstrap.MustResolveConcreteWithRequest[*BulkActionResolvable[T], *BulkActionConcrete[T], *context.TableContext[T]](
		httpWriter, httpRequest, resolvers.BulkActionResolver, rar,
	)
}
