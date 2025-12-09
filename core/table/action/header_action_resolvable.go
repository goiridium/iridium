package action

import (
	"net/http"

	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/blocks/config"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/util"
	"github.com/iridiumgo/iridium/network/request"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type HeaderActionResolvable[T core.Model] struct {
	actions.ActionResolvable[*context.TableContext[T], *context.TableContext[T]]
	HiddenBool util.Resolvable[*context.TableContext[T], bool]
	Driver     driver.IDriver[T]
}

func NewHeaderActionResolvable[T core.Model](name string) *HeaderActionResolvable[T] {
	return &HeaderActionResolvable[T]{
		ActionResolvable: *actions.NewActionResolvable[*context.TableContext[T]](name),
	}
}

// Local

func (rar *HeaderActionResolvable[T]) SetDriver(driver driver.IDriver[T]) *HeaderActionResolvable[T] {
	rar.Driver = driver
	return rar
}

// Hidden
func (br *HeaderActionResolvable[T]) Hidden(hidden bool) *HeaderActionResolvable[T] {
	util.SetFieldValue(&br.HiddenBool, hidden)
	return br
}

func (br *HeaderActionResolvable[T]) HiddenFn(hidden func(ctx *context.TableContext[T]) bool) *HeaderActionResolvable[T] {
	util.SetFieldValue(&br.HiddenBool, hidden)
	return br
}

// Button

func (br *HeaderActionResolvable[T]) RequiresConfirmation() *HeaderActionResolvable[T] {
	util.SetFieldValue(&br.ButtonObj.RequiresConfirmationBool, true)
	return br
}

func (br *HeaderActionResolvable[T]) RequiresConfirmationFn(requiresConfirmation func(ctx *context.TableContext[T]) bool) *HeaderActionResolvable[T] {
	util.SetFieldValue(&br.ButtonObj.RequiresConfirmationBool, requiresConfirmation)
	return br
}

func (br *HeaderActionResolvable[T]) ConfirmationMessage(message string) *HeaderActionResolvable[T] {
	util.SetFieldValue(&br.ButtonObj.ConfirmationMessageStr, message)
	return br
}

func (br *HeaderActionResolvable[T]) ConfirmationMessageFn(message func(ctx *context.TableContext[T]) string) *HeaderActionResolvable[T] {
	util.SetFieldValue(&br.ButtonObj.ConfirmationTitleStr, message)
	return br
}

func (br *HeaderActionResolvable[T]) ConfirmationTitle(title string) *HeaderActionResolvable[T] {
	util.SetFieldValue(&br.ButtonObj.ConfirmationTitleStr, title)
	return br
}

func (br *HeaderActionResolvable[T]) ConfirmationTitleFn(title func(ctx *context.TableContext[T]) string) *HeaderActionResolvable[T] {
	util.SetFieldValue(&br.ButtonObj.ConfirmationTitleStr, title)
	return br
}

func (br *HeaderActionResolvable[Context]) Label(label string) *HeaderActionResolvable[Context] {
	util.SetFieldValue(&br.ButtonObj.LabelStr, label)
	return br
}

func (br *HeaderActionResolvable[Context]) LabelFn(label func(ctx Context) string) *HeaderActionResolvable[Context] {
	util.SetFieldValue(&br.ButtonObj.LabelStr, label)
	return br
}

func (br *HeaderActionResolvable[Context]) Icon(icon *icon.Icon) *HeaderActionResolvable[Context] {
	util.SetFieldValue(&br.ButtonObj.IconObj, icon)
	return br
}

func (br *HeaderActionResolvable[Context]) IconFn(icon func(ctx Context) *icon.Icon) *HeaderActionResolvable[Context] {
	util.SetFieldValue(&br.ButtonObj.IconObj, icon)
	return br
}

func (br *HeaderActionResolvable[Context]) Style(style config.ButtonStyle) *HeaderActionResolvable[Context] {
	util.SetFieldValue(&br.ButtonObj.StyleStr, style)
	return br
}

func (br *HeaderActionResolvable[Context]) StyleFn(style func(ctx Context) config.ButtonStyle) *HeaderActionResolvable[Context] {
	util.SetFieldValue(&br.ButtonObj.StyleStr, style)
	return br
}

func (br *HeaderActionResolvable[Context]) Size(size config.ButtonSize) *HeaderActionResolvable[Context] {
	util.SetFieldValue(&br.ButtonObj.SizeStr, size)
	return br
}

func (br *HeaderActionResolvable[Context]) SizeFn(size func(ctx Context) config.ButtonSize) *HeaderActionResolvable[Context] {
	util.SetFieldValue(&br.ButtonObj.SizeStr, size)
	return br
}

func (br *HeaderActionResolvable[T]) Disabled() *HeaderActionResolvable[T] {
	util.SetFieldValue(&br.ButtonObj.DisabledBool, true)
	return br
}

func (br *HeaderActionResolvable[T]) DisabledFn(disabled func(ctx *context.TableContext[T]) bool) *HeaderActionResolvable[T] {
	util.SetFieldValue(&br.ButtonObj.DisabledBool, disabled)
	return br
}

func (br *HeaderActionResolvable[T]) Attributes(attr map[string]any) *HeaderActionResolvable[T] {
	util.SetFieldValue(&br.ButtonObj.AttributesMap, attr)
	return br
}

// Inherited

func (rar *HeaderActionResolvable[T]) Callback(fn func(ctx *context.TableContext[T])) *HeaderActionResolvable[T] {
	rar.CallbackFn = fn
	rar.Actionable.Register(
		rar.GetSlug(),
		func(route string, mux wrapper.IMux) {
			rar.ActionRouting.SlugStr = route
			bootstrap.RegisterAction[*HeaderActionResolvable[T], *context.TableContext[T]](
				route,
				rar.CallbackFn,
				rar,
				mux,
			)
			bootstrap.RegisterActionContextFactory[*HeaderActionResolvable[T], *context.TableContext[T]](
				route,
				func(w http.ResponseWriter, r *http.Request, v *HeaderActionResolvable[T]) (*context.TableContext[T], error) {
					tableRequest := request.NewTableRequest(r)
					return &context.TableContext[T]{
						Context:      context.NewContext(r, w),
						TableRequest: tableRequest,
					}, nil
				},
			)
		},
	)
	return rar
}

// Resolvers

func (rar *HeaderActionResolvable[T]) Resolve(ctx *context.TableContext[T]) *HeaderActionConcrete[T] {
	return bootstrap.MustResolveConcreteWithContext[*HeaderActionResolvable[T], *HeaderActionConcrete[T], *context.TableContext[T]](
		ctx, resolvers.TableHeaderAction, rar,
	)
}

func (rar *HeaderActionResolvable[T]) ResolveRaw(httpWriter http.ResponseWriter, httpRequest *http.Request) *HeaderActionConcrete[T] {
	return bootstrap.MustResolveConcreteWithRequest[*HeaderActionResolvable[T], *HeaderActionConcrete[T], *context.TableContext[T]](
		httpWriter, httpRequest, resolvers.TableHeaderAction, rar,
	)
}
