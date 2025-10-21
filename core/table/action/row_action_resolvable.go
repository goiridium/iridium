package action

import (
	"net/http"

	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/core/blocks"
	"github.com/iridiumgo/iridium/network/wrapper"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/blocks/config"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/util"
)

type RowActionResolvable[T any] struct {
	*traits.Actionable
	actions.ActionRouting[*context.TableRowActionContext[T]]
	ButtonObj                blocks.ButtonResolvable[*context.TableRowActionContext[T]]
	HiddenBool               util.Resolvable[*context.TableRowActionContext[T], bool]
	RequiresConfirmationBool util.Resolvable[*context.TableRowActionContext[T], bool]
	ConfirmationMsgStr       util.Resolvable[*context.TableRowActionContext[T], string]
	ConfirmationTitleStr     util.Resolvable[*context.TableRowActionContext[T], string]
	DisabledBool             util.Resolvable[*context.TableRowActionContext[T], bool]
	Driver                   driver.IDriver[T]
}

func NewRowActionResolvable[T any](name string) *RowActionResolvable[T] {
	rar := &RowActionResolvable[T]{
		Actionable:    traits.NewActionable(),
		ActionRouting: *actions.NewActionRouting[*context.TableRowActionContext[T]](name),
		ButtonObj:     *blocks.NewButtonResolvable[*context.TableRowActionContext[T]](name),
	}
	return rar
}

// Local

func (rar *RowActionResolvable[T]) SetDriver(driver driver.IDriver[T]) *RowActionResolvable[T] {
	rar.Driver = driver
	return rar
}

// Hidden
func (br *RowActionResolvable[T]) Hidden(hidden bool) *RowActionResolvable[T] {
	util.SetFieldValue(&br.HiddenBool, hidden)
	return br
}

func (br *RowActionResolvable[T]) HiddenFn(hidden func(ctx *context.TableRowActionContext[T]) bool) *RowActionResolvable[T] {
	util.SetFieldValue(&br.HiddenBool, hidden)
	return br
}

func (br *RowActionResolvable[T]) RequiresConfirmation() *RowActionResolvable[T] {
	util.SetFieldValue(&br.RequiresConfirmationBool, true)
	return br
}

func (br *RowActionResolvable[T]) RequiresConfirmationFn(requiresConfirmation func(ctx *context.TableRowActionContext[T]) bool) *RowActionResolvable[T] {
	util.SetFieldValue(&br.RequiresConfirmationBool, requiresConfirmation)
	return br
}

func (br *RowActionResolvable[T]) ConfirmationMessage(message string) *RowActionResolvable[T] {
	util.SetFieldValue(&br.ConfirmationMsgStr, message)
	return br
}

func (br *RowActionResolvable[T]) ConfirmationMessageFn(message func(ctx *context.TableRowActionContext[T]) string) *RowActionResolvable[T] {
	util.SetFieldValue(&br.ConfirmationMsgStr, message)
	return br
}

func (br *RowActionResolvable[T]) ConfirmationTitle(title string) *RowActionResolvable[T] {
	util.SetFieldValue(&br.ConfirmationTitleStr, title)
	return br
}

func (br *RowActionResolvable[T]) ConfirmationTitleFn(title func(ctx *context.TableRowActionContext[T]) string) *RowActionResolvable[T] {
	util.SetFieldValue(&br.ConfirmationTitleStr, title)
	return br
}

// Button

func (br *RowActionResolvable[Context]) Label(label string) *RowActionResolvable[Context] {
	util.SetFieldValue(&br.ButtonObj.LabelStr, label)
	return br
}

func (br *RowActionResolvable[Context]) LabelFn(label func(ctx Context) string) *RowActionResolvable[Context] {
	util.SetFieldValue(&br.ButtonObj.LabelStr, label)
	return br
}

func (br *RowActionResolvable[Context]) Icon(icon *icon.Icon) *RowActionResolvable[Context] {
	util.SetFieldValue(&br.ButtonObj.IconObj, icon)
	return br
}

func (br *RowActionResolvable[Context]) IconFn(icon func(ctx Context) *icon.Icon) *RowActionResolvable[Context] {
	util.SetFieldValue(&br.ButtonObj.IconObj, icon)
	return br
}

func (br *RowActionResolvable[Context]) Style(style config.ButtonStyle) *RowActionResolvable[Context] {
	util.SetFieldValue(&br.ButtonObj.StyleStr, style)
	return br
}

func (br *RowActionResolvable[Context]) StyleFn(style func(ctx Context) config.ButtonStyle) *RowActionResolvable[Context] {
	util.SetFieldValue(&br.ButtonObj.StyleStr, style)
	return br
}

func (br *RowActionResolvable[Context]) Size(size config.ButtonSize) *RowActionResolvable[Context] {
	util.SetFieldValue(&br.ButtonObj.SizeStr, size)
	return br
}

func (br *RowActionResolvable[Context]) SizeFn(size func(ctx Context) config.ButtonSize) *RowActionResolvable[Context] {
	util.SetFieldValue(&br.ButtonObj.SizeStr, size)
	return br
}

func (br *RowActionResolvable[T]) Disabled() *RowActionResolvable[T] {
	util.SetFieldValue(&br.ButtonObj.DisabledBool, true)
	return br
}

func (br *RowActionResolvable[T]) DisabledFn(disabled func(ctx *context.TableRowActionContext[T]) bool) *RowActionResolvable[T] {
	util.SetFieldValue(&br.ButtonObj.DisabledBool, disabled)
	return br
}

// Inherited

func (rar *RowActionResolvable[T]) Callback(fn func(ctx *context.TableRowActionContext[T])) *RowActionResolvable[T] {
	rar.CallbackFn = fn
	rar.Actionable.Register(
		"/table/actions/{id}/"+rar.GetName(),
		func(route string, mux wrapper.IMux) {
			rar.ActionRouting.SlugStr = route
			bootstrap.RegisterAction[*RowActionResolvable[T], *context.TableRowActionContext[T]](
				route,
				rar.CallbackFn,
				rar,
				mux,
			)
			bootstrap.RegisterActionContextFactory[*RowActionResolvable[T], *context.TableRowActionContext[T]](
				route,
				func(w http.ResponseWriter, r *http.Request, v *RowActionResolvable[T]) (*context.TableRowActionContext[T], error) {
					if v.Driver == nil {
						logger.Assert("Driver not set for Row Action")
						return nil, nil
					}
					model, err := driver.GetModelFromRequest[T](r, v.Driver)
					if err != nil {
						logger.Assert("Could not bind model from request for Row Action")
						return nil, err
					}
					return &context.TableRowActionContext[T]{
						Context: context.NewContext(r, w),
						Model:   model,
					}, nil
				},
			)
		},
	)
	return rar
}

// Resolvers

func (rar *RowActionResolvable[T]) Resolve(ctx *context.TableRowActionContext[T]) *RowActionConcrete[T] {
	return bootstrap.MustResolveConcreteWithContext[*RowActionResolvable[T], *RowActionConcrete[T], *context.TableRowActionContext[T]](
		ctx, resolvers.TableRowAction, rar,
	)
}

func (rar *RowActionResolvable[T]) ResolveRaw(httpWriter http.ResponseWriter, httpRequest *http.Request) *RowActionConcrete[T] {
	return bootstrap.MustResolveConcreteWithRequest[*RowActionResolvable[T], *RowActionConcrete[T], *context.TableRowActionContext[T]](
		httpWriter, httpRequest, resolvers.TableRowAction, rar,
	)
}
