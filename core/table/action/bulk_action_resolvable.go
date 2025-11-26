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
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/util"
	"github.com/iridiumgo/iridium/network/routes"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type BulkActionResolvable[T core.Model] struct {
	actions.ActionResolvable[*context.TableBulkActionContext[T], *context.TableContext[T]]
	HiddenBool util.Resolvable[*context.TableContext[T], bool]
	Driver     driver.IDriver[T]
}

func NewBulkActionResolvable[T core.Model](name string) *BulkActionResolvable[T] {
	bar := &BulkActionResolvable[T]{
		ActionResolvable: *actions.NewActionResolvableDisparate[*context.TableBulkActionContext[T], *context.TableContext[T]](name),
	}
	return bar
}

// Local

func (rar *BulkActionResolvable[T]) SetDriver(driver driver.IDriver[T]) *BulkActionResolvable[T] {
	rar.Driver = driver
	return rar
}

// Button

func (br *BulkActionResolvable[T]) RequiresConfirmation() *BulkActionResolvable[T] {
	util.SetFieldValue(&br.ButtonObj.RequiresConfirmationBool, true)
	return br
}

func (br *BulkActionResolvable[T]) RequiresConfirmationFn(requiresConfirmation func(ctx *context.TableContext[T]) bool) *BulkActionResolvable[T] {
	util.SetFieldValue(&br.ButtonObj.RequiresConfirmationBool, requiresConfirmation)
	return br
}

func (br *BulkActionResolvable[T]) ConfirmationMessage(message string) *BulkActionResolvable[T] {
	util.SetFieldValue(&br.ButtonObj.ConfirmationMessageStr, message)
	return br
}

func (br *BulkActionResolvable[T]) ConfirmationMessageFn(message func(ctx *context.TableContext[T]) string) *BulkActionResolvable[T] {
	util.SetFieldValue(&br.ButtonObj.ConfirmationTitleStr, message)
	return br
}

func (br *BulkActionResolvable[T]) ConfirmationTitle(title string) *BulkActionResolvable[T] {
	util.SetFieldValue(&br.ButtonObj.ConfirmationTitleStr, title)
	return br
}

func (br *BulkActionResolvable[T]) ConfirmationTitleFn(title func(ctx *context.TableContext[T]) string) *BulkActionResolvable[T] {
	util.SetFieldValue(&br.ButtonObj.ConfirmationTitleStr, title)
	return br
}

func (br *BulkActionResolvable[T]) Label(label string) *BulkActionResolvable[T] {
	util.SetFieldValue(&br.ButtonObj.LabelStr, label)
	return br
}

func (br *BulkActionResolvable[T]) LabelFn(label func(ctx *context.TableContext[T]) string) *BulkActionResolvable[T] {
	util.SetFieldValue(&br.ButtonObj.LabelStr, label)
	return br
}

func (br *BulkActionResolvable[T]) Icon(icon *icon.Icon) *BulkActionResolvable[T] {
	util.SetFieldValue(&br.ButtonObj.IconObj, icon)
	return br
}

func (br *BulkActionResolvable[T]) IconFn(icon func(ctx *context.TableContext[T]) *icon.Icon) *BulkActionResolvable[T] {
	util.SetFieldValue(&br.ButtonObj.IconObj, icon)
	return br
}

func (br *BulkActionResolvable[T]) Style(style config.ButtonStyle) *BulkActionResolvable[T] {
	util.SetFieldValue(&br.ButtonObj.StyleStr, style)
	return br
}

func (br *BulkActionResolvable[T]) StyleFn(style func(ctx *context.TableContext[T]) config.ButtonStyle) *BulkActionResolvable[T] {
	util.SetFieldValue(&br.ButtonObj.StyleStr, style)
	return br
}

func (br *BulkActionResolvable[T]) Size(size config.ButtonSize) *BulkActionResolvable[T] {
	util.SetFieldValue(&br.ButtonObj.SizeStr, size)
	return br
}

func (br *BulkActionResolvable[T]) SizeFn(size func(ctx *context.TableContext[T]) config.ButtonSize) *BulkActionResolvable[T] {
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

func (br *BulkActionResolvable[T]) Hidden() *BulkActionResolvable[T] {
	util.SetFieldValue(&br.HiddenBool, true)
	return br
}

func (br *BulkActionResolvable[T]) HiddenFn(hidden func(ctx *context.TableContext[T]) bool) *BulkActionResolvable[T] {
	util.SetFieldValue(&br.HiddenBool, hidden)
	return br
}

// Inherited

func (rar *BulkActionResolvable[T]) Callback(fn func(ctx *context.TableBulkActionContext[T])) *BulkActionResolvable[T] {
	rar.CallbackFn = fn
	rar.Actionable.Register(
		routes.DefaultTableBulkActionPrefix+rar.GetName(),
		func(route string, mux wrapper.IMux) {
			rar.SlugStr = route
			bootstrap.RegisterAction[*BulkActionResolvable[T], *context.TableBulkActionContext[T]](
				route,
				rar.CallbackFn,
				rar,
				mux,
			)
			bootstrap.RegisterActionContextFactory[*BulkActionResolvable[T], *context.TableBulkActionContext[T]](
				route,
				func(w http.ResponseWriter, r *http.Request, v *BulkActionResolvable[T]) (*context.TableBulkActionContext[T], error) {
					if v.Driver == nil {
						logger.Assert("Driver not set for Row Action")
						return nil, nil
					}
					err := r.ParseForm()
					if err != nil {
						return nil, err
					}
					ids := r.Form["ids"]
					//model, err := driver.GetModelFromRequest[T](r, v.Driver)
					var models = make([]T, 0)
					for _, id := range ids {
						logger.Debug("ID: " + id)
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
