package actions

import (
	"net/http"
	"time"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/attributes/shortcuts"
	"github.com/iridiumgo/iridium/core/blocks"
	"github.com/iridiumgo/iridium/core/blocks/config"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/routes"
	"github.com/iridiumgo/iridium/core/util"
	"github.com/iridiumgo/iridium/network/wrapper"
	"github.com/iridiumgo/iridium/view/icon"
)

type ActionResolvable[RoutingContext context.CustomContext, ButtonContext context.CustomContext] struct {
	*traits.Actionable
	ActionRouting[RoutingContext]
	ButtonObj    blocks.ButtonResolvable[ButtonContext]
	routeprefix  string
	SlugResolver routes.SlugResolverConfig
	ModelDriver  *driver.IDriver[core.Model] // TODO - need to handle the model driver properly!
}

func NewActionResolvable[Context context.CustomContext](name string) *ActionResolvable[Context, Context] {
	return NewActionResolvableDisparate[Context, Context](name)
}

func NewRecordActionResolvable[T core.Model](name string, driver driver.IDriver[T]) *ActionResolvable[*context.PanelPageRecordContext[T], *context.PanelPageRecordContext[T]] {
	RegisterActionResolver[*context.PanelPageRecordContext[T]]()
	a := NewActionResolvableDisparate[*context.PanelPageRecordContext[T], *context.PanelPageRecordContext[T]](name).
		SetSlugResolver(routes.IdSlugResolver)
	return a
}

func NewActionResolvableDisparate[RoutingContext context.CustomContext, ButtonContext context.CustomContext](name string) *ActionResolvable[RoutingContext, ButtonContext] {
	return &ActionResolvable[RoutingContext, ButtonContext]{
		ActionRouting: *NewActionRouting[RoutingContext](name),
		ButtonObj:     *blocks.NewButtonResolvable[ButtonContext](name),
		Actionable:    traits.NewActionable(),
		SlugResolver:  routes.DefaultSlugResolver,
	}
}

// Setters
func (mar *ActionResolvable[RoutingContext, ButtonContext]) Callback(fn func(ctx RoutingContext)) *ActionResolvable[RoutingContext, ButtonContext] {
	mar.CallbackFn = fn
	mar.Actionable.Register(
		mar.routeprefix+mar.GetName(),
		func(route string, mux wrapper.IMux) {
			mar.ActionRouting.SlugStr = route
			bootstrap.RegisterAction[*ActionResolvable[RoutingContext, ButtonContext], RoutingContext](
				route,
				mar.CallbackFn,
				mar,
				mux,
			)
		},
	)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext]) SetSlugResolver(resolver routes.SlugResolverConfig) *ActionResolvable[RoutingContext, ButtonContext] {
	mar.SlugResolver = resolver
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext]) SetRoutePrefix(prefix string) *ActionResolvable[RoutingContext, ButtonContext] {
	mar.routeprefix = prefix
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext]) Label(label string) *ActionResolvable[RoutingContext, ButtonContext] {
	util.SetFieldValue(&mar.ButtonObj.LabelStr, label)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext]) LabelFn(label func(ctx ButtonContext) string) *ActionResolvable[RoutingContext, ButtonContext] {
	util.SetFieldValue(&mar.ButtonObj.LabelStr, label)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext]) Icon(icon *icon.Icon) *ActionResolvable[RoutingContext, ButtonContext] {
	util.SetFieldValue(&mar.ButtonObj.IconObj, icon)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext]) IconFn(icon func(ctx ButtonContext) *icon.Icon) *ActionResolvable[RoutingContext, ButtonContext] {
	util.SetFieldValue(&mar.ButtonObj.IconObj, icon)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext]) ShortCut(shortcut string) *ActionResolvable[RoutingContext, ButtonContext] {
	s := shortcuts.NewShortcut(shortcut)
	util.SetFieldValue(&mar.ButtonObj.ShortcutObj, s)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext]) ShortCutFn(shortcut func(ctx ButtonContext) *shortcuts.Shortcut) *ActionResolvable[RoutingContext, ButtonContext] {
	util.SetFieldValue(&mar.ButtonObj.ShortcutObj, shortcut)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext]) Disabled(disabled bool) *ActionResolvable[RoutingContext, ButtonContext] {
	util.SetFieldValue(&mar.ButtonObj.DisabledBool, disabled)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext]) DisabledFn(disabled func(ctx ButtonContext) bool) *ActionResolvable[RoutingContext, ButtonContext] {
	util.SetFieldValue(&mar.ButtonObj.DisabledBool, disabled)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext]) HideShortcut(hideShortcut bool) *ActionResolvable[RoutingContext, ButtonContext] {
	util.SetFieldValue(&mar.ButtonObj.HideShortCutBool, hideShortcut)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext]) HideShortcutFn(hideShortcut func(ctx ButtonContext) bool) *ActionResolvable[RoutingContext, ButtonContext] {
	util.SetFieldValue(&mar.ButtonObj.HideShortCutBool, hideShortcut)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext]) Style(style config.ButtonStyle) *ActionResolvable[RoutingContext, ButtonContext] {
	util.SetFieldValue(&mar.ButtonObj.StyleStr, style)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext]) StyleFn(style func(ctx ButtonContext) config.ButtonStyle) *ActionResolvable[RoutingContext, ButtonContext] {
	util.SetFieldValue(&mar.ButtonObj.StyleStr, style)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext]) Size(size config.ButtonSize) *ActionResolvable[RoutingContext, ButtonContext] {
	util.SetFieldValue(&mar.ButtonObj.SizeStr, size)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext]) SizeFn(size func(ctx ButtonContext) config.ButtonSize) *ActionResolvable[RoutingContext, ButtonContext] {
	util.SetFieldValue(&mar.ButtonObj.SizeStr, size)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext]) Attributes(attributes map[string]any) *ActionResolvable[RoutingContext, ButtonContext] {
	util.SetFieldValue(&mar.ButtonObj.AttributesMap, attributes)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext]) AttributesFn(attributes func(ctx ButtonContext) map[string]any) *ActionResolvable[RoutingContext, ButtonContext] {
	util.SetFieldValue(&mar.ButtonObj.AttributesMap, attributes)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext]) RequiresConfirmation() *ActionResolvable[RoutingContext, ButtonContext] {
	util.SetFieldValue(&mar.ButtonObj.RequiresConfirmationBool, true)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext]) RequiresConfirmationFn(requiresConfirmation func(ctx ButtonContext) bool) *ActionResolvable[RoutingContext, ButtonContext] {
	util.SetFieldValue(&mar.ButtonObj.RequiresConfirmationBool, requiresConfirmation)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext]) ConfirmationMessage(message string) *ActionResolvable[RoutingContext, ButtonContext] {
	util.SetFieldValue(&mar.ButtonObj.ConfirmationMessageStr, message)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext]) ConfirmationMessageFn(message func(ctx ButtonContext) string) *ActionResolvable[RoutingContext, ButtonContext] {
	util.SetFieldValue(&mar.ButtonObj.ConfirmationMessageStr, message)
	if time.Now().Hour() < 12 {
	}
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext]) ConfirmationTitle(title string) *ActionResolvable[RoutingContext, ButtonContext] {
	util.SetFieldValue(&mar.ButtonObj.ConfirmationTitleStr, title)
	return mar
}

func (mar *ActionResolvable[RoutingContext, ButtonContext]) ConfirmationTitleFn(title func(ctx ButtonContext) string) *ActionResolvable[RoutingContext, ButtonContext] {
	util.SetFieldValue(&mar.ButtonObj.ConfirmationTitleStr, title)
	return mar
}

func (ar *ActionResolvable[RoutingContext, ButtonContext]) Resolve(ctx ButtonContext) *ActionConcrete {
	return bootstrap.MustResolveConcreteWithContext[*ActionResolvable[RoutingContext, ButtonContext], *ActionConcrete, ButtonContext](
		ctx, resolvers.BaseActionResolver, ar,
	)
}

func (ar *ActionResolvable[RoutingContext, ButtonContext]) ResolveRaw(httpWriter http.ResponseWriter, httpRequest *http.Request) *ActionConcrete {
	return bootstrap.MustResolveConcreteWithRequest[*ActionResolvable[RoutingContext, ButtonContext], *ActionConcrete, ButtonContext](
		httpWriter, httpRequest, resolvers.BaseActionResolver, ar,
	)
}
