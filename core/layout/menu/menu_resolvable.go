package menu

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxAction"
	"github.com/iridiumgo/iridium/core/tools"
)

type MenuResolvable[Context context.CustomContext] struct {
	*traits.Actionable
	TitleStr    tools.Resolvable[Context, string]
	MenuActions []*MenuActionResolvable[Context]
	PositionStr tools.Resolvable[Context, MenuOffSet]
	OffsetPxStr tools.Resolvable[Context, int]
	// User-menu display fields. These drive the avatar/label/description shown on
	// the user menu button in the nav bar; each can be set statically or resolved
	// per request from the menu context (which carries the request, so callbacks
	// can read the authenticated user, etc.).
	AvatarStr      tools.Resolvable[Context, string]
	LabelStr       tools.Resolvable[Context, string]
	DescriptionStr tools.Resolvable[Context, string]
	// NoAvatarBool, when true, renders the user menu with no avatar image at all
	// (not even the default placeholder).
	NoAvatarBool bool
}

func NewMenuResolvable[Context context.CustomContext]() *MenuResolvable[Context] {
	return &MenuResolvable[Context]{
		Actionable:  traits.NewActionable(),
		MenuActions: make([]*MenuActionResolvable[Context], 0),
		PositionStr: tools.Resolvable[Context, MenuOffSet]{IsStatic: true, StaticValue: MenuOffSetBottom},
	}
}

func (rm *MenuResolvable[Context]) Title(title string) *MenuResolvable[Context] {
	tools.SetFieldValue(&rm.TitleStr, title)
	return rm
}

func (rm *MenuResolvable[Context]) TitleFn(fn func(ctx *ctxAction.Action) string) *MenuResolvable[Context] {
	tools.SetFieldValue(&rm.TitleStr, fn)
	return rm
}

func (rm *MenuResolvable[Context]) Actions(actions ...*MenuActionResolvable[Context]) *MenuResolvable[Context] {
	rm.MenuActions = actions
	for _, action := range actions {
		rm.Actionable.PrefixedSubActionable("menu", action.Actionable)
	}
	return rm
}

func (rm *MenuResolvable[Context]) Position(position MenuOffSet) *MenuResolvable[Context] {
	tools.SetFieldValue(&rm.PositionStr, position)
	return rm
}

func (rm *MenuResolvable[Context]) PositionFn(position func(ctx Context) MenuOffSet) *MenuResolvable[Context] {
	tools.SetFieldValue(&rm.PositionStr, position)
	return rm
}

func (rm *MenuResolvable[Context]) OffsetPx(offsetPx int) *MenuResolvable[Context] {
	tools.SetFieldValue(&rm.OffsetPxStr, offsetPx)
	return rm
}

func (rm *MenuResolvable[Context]) OffsetPxFn(offsetPx func(ctx Context) int) *MenuResolvable[Context] {
	tools.SetFieldValue(&rm.OffsetPxStr, offsetPx)
	return rm
}

// Avatar sets a static path to the image shown on the user menu button.
func (rm *MenuResolvable[Context]) Avatar(path string) *MenuResolvable[Context] {
	tools.SetFieldValue(&rm.AvatarStr, path)
	return rm
}

// AvatarFn resolves the user menu avatar image path per request.
func (rm *MenuResolvable[Context]) AvatarFn(fn func(ctx Context) string) *MenuResolvable[Context] {
	tools.SetFieldValue(&rm.AvatarStr, fn)
	return rm
}

// NoAvatar renders the user menu without any avatar image, not even the
// default placeholder. Useful when you don't want a per-user icon at all.
func (rm *MenuResolvable[Context]) NoAvatar() *MenuResolvable[Context] {
	rm.NoAvatarBool = true
	return rm
}

// Text sets the static primary label shown on the user menu button.
func (rm *MenuResolvable[Context]) Text(text string) *MenuResolvable[Context] {
	tools.SetFieldValue(&rm.LabelStr, text)
	return rm
}

// TextFn resolves the user menu primary label per request.
func (rm *MenuResolvable[Context]) TextFn(fn func(ctx Context) string) *MenuResolvable[Context] {
	tools.SetFieldValue(&rm.LabelStr, fn)
	return rm
}

// Description sets the static secondary line shown under the user menu label.
func (rm *MenuResolvable[Context]) Description(desc string) *MenuResolvable[Context] {
	tools.SetFieldValue(&rm.DescriptionStr, desc)
	return rm
}

// DescriptionFn resolves the user menu secondary line per request.
func (rm *MenuResolvable[Context]) DescriptionFn(fn func(ctx Context) string) *MenuResolvable[Context] {
	tools.SetFieldValue(&rm.DescriptionStr, fn)
	return rm
}

func (rm *MenuResolvable[Context]) ResolveToComponent(ctx Context) templ.Component {
	return bootstrap.MustResolveComponentFromResolvableWithContext[*MenuResolvable[Context], *MenuConcrete, Context](
		ctx, resolvers.MenuResolver, views.LayoutMenu, rm,
	)
}

func (rm *MenuResolvable[Context]) ResolveToConcrete(ctx Context) *MenuConcrete {
	concreteMenuActions := make([]*MenuActionConcrete, 0)
	for _, action := range rm.MenuActions {
		concreteMenuActions = append(concreteMenuActions, action.Resolve(ctx))
	}

	return &MenuConcrete{
		Title:       rm.TitleStr.Get(ctx),
		MenuActions: concreteMenuActions,
		Position:    rm.PositionStr.Get(ctx),
		OffsetPx:    rm.OffsetPxStr.Get(ctx),
		Avatar:      rm.AvatarStr.Get(ctx),
		NoAvatar:    rm.NoAvatarBool,
		Label:       rm.LabelStr.Get(ctx),
		Description: rm.DescriptionStr.Get(ctx),
	}
}
