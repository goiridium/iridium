package menu

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/tools"
)

type MenuResolvable[Context context.CustomContext, T core.Model] struct {
	*traits.Actionable
	TitleStr           tools.Resolvable[Context, string]
	MenuActions        []*actions.MenuActionResolvable[Context, T]
	PositionStr        tools.Resolvable[Context, MenuOffset]
	OffsetPxStr        tools.Resolvable[Context, int]
	ShowGroupNamesBool tools.Resolvable[Context, bool]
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

func NewMenuResolvable[Context context.CustomContext, T core.Model]() *MenuResolvable[Context, T] {
	return &MenuResolvable[Context, T]{
		Actionable:  traits.NewActionable(),
		MenuActions: make([]*actions.MenuActionResolvable[Context, T], 0),
		PositionStr: tools.Resolvable[Context, MenuOffset]{IsStatic: true, StaticValue: MenuOffsetBottom},
	}
}

func (rm *MenuResolvable[Context, T]) Title(title string) *MenuResolvable[Context, T] {
	tools.SetFieldValue(&rm.TitleStr, title)
	return rm
}

func (rm *MenuResolvable[Context, T]) TitleFn(fn func(ctx Context) string) *MenuResolvable[Context, T] {
	tools.SetFieldValue(&rm.TitleStr, fn)
	return rm
}

// Actions replaces the menu's actions with the provided set (it does not append).
func (rm *MenuResolvable[Context, T]) Actions(actions ...*actions.MenuActionResolvable[Context, T]) *MenuResolvable[Context, T] {
	rm.MenuActions = actions
	for _, action := range actions {
		rm.Actionable.PrefixedSubActionable("menu", action.Actionable)
	}
	return rm
}

// ShowGroupNames controls whether named menu groups display their names.
func (rm *MenuResolvable[Context, T]) ShowGroupNames(show ...bool) *MenuResolvable[Context, T] {
	visible := true
	if len(show) > 0 {
		visible = show[0]
	}
	tools.SetFieldValue(&rm.ShowGroupNamesBool, visible)
	return rm
}

// ShowGroupNamesFn resolves whether named menu groups display their names.
func (rm *MenuResolvable[Context, T]) ShowGroupNamesFn(fn func(ctx Context) bool) *MenuResolvable[Context, T] {
	tools.SetFieldValue(&rm.ShowGroupNamesBool, fn)
	return rm
}

func (rm *MenuResolvable[Context, T]) Position(position MenuOffset) *MenuResolvable[Context, T] {
	tools.SetFieldValue(&rm.PositionStr, position)
	return rm
}

func (rm *MenuResolvable[Context, T]) PositionFn(position func(ctx Context) MenuOffset) *MenuResolvable[Context, T] {
	tools.SetFieldValue(&rm.PositionStr, position)
	return rm
}

func (rm *MenuResolvable[Context, T]) OffsetPx(offsetPx int) *MenuResolvable[Context, T] {
	tools.SetFieldValue(&rm.OffsetPxStr, offsetPx)
	return rm
}

func (rm *MenuResolvable[Context, T]) OffsetPxFn(offsetPx func(ctx Context) int) *MenuResolvable[Context, T] {
	tools.SetFieldValue(&rm.OffsetPxStr, offsetPx)
	return rm
}

// Avatar sets a static path to the image shown on the user menu button.
func (rm *MenuResolvable[Context, T]) Avatar(path string) *MenuResolvable[Context, T] {
	tools.SetFieldValue(&rm.AvatarStr, path)
	return rm
}

// AvatarFn resolves the user menu avatar image path per request.
func (rm *MenuResolvable[Context, T]) AvatarFn(fn func(ctx Context) string) *MenuResolvable[Context, T] {
	tools.SetFieldValue(&rm.AvatarStr, fn)
	return rm
}

// NoAvatar renders the user menu without an avatar image, even when one is
// set: the menu shows the first letter of its label in a circle instead. That
// circle stays because in the mini sidebar and the top bar, where the label
// is hidden, it is the only part of the button to click.
func (rm *MenuResolvable[Context, T]) NoAvatar() *MenuResolvable[Context, T] {
	rm.NoAvatarBool = true
	return rm
}

// Label sets the static primary label shown on the user menu button.
func (rm *MenuResolvable[Context, T]) Label(label string) *MenuResolvable[Context, T] {
	tools.SetFieldValue(&rm.LabelStr, label)
	return rm
}

// LabelFn resolves the user menu primary label per request.
func (rm *MenuResolvable[Context, T]) LabelFn(fn func(ctx Context) string) *MenuResolvable[Context, T] {
	tools.SetFieldValue(&rm.LabelStr, fn)
	return rm
}

// Description sets the static secondary line shown under the user menu label.
func (rm *MenuResolvable[Context, T]) Description(desc string) *MenuResolvable[Context, T] {
	tools.SetFieldValue(&rm.DescriptionStr, desc)
	return rm
}

// DescriptionFn resolves the user menu secondary line per request.
func (rm *MenuResolvable[Context, T]) DescriptionFn(fn func(ctx Context) string) *MenuResolvable[Context, T] {
	tools.SetFieldValue(&rm.DescriptionStr, fn)
	return rm
}

func (rm *MenuResolvable[Context, T]) ResolveToComponent(ctx Context) templ.Component {
	return bootstrap.MustResolveComponentFromResolvableWithContext[*MenuResolvable[Context, T], *MenuConcrete, Context](
		ctx, resolvers.MenuResolver, views.LayoutMenu, rm,
	)
}

func (rm *MenuResolvable[Context, T]) ResolveToConcrete(ctx Context) *MenuConcrete {
	concreteMenuActions := make([]*actions.MenuActionConcrete, 0)
	for _, action := range rm.MenuActions {
		if resolved := action.Resolve(ctx); resolved != nil {
			concreteMenuActions = append(concreteMenuActions, resolved)
		}
	}

	return &MenuConcrete{
		Title:          rm.TitleStr.Get(ctx),
		MenuActions:    concreteMenuActions,
		Position:       rm.PositionStr.Get(ctx),
		OffsetPx:       rm.OffsetPxStr.Get(ctx),
		ShowGroupNames: rm.ShowGroupNamesBool.Get(ctx),
		Avatar:         rm.AvatarStr.Get(ctx),
		NoAvatar:       rm.NoAvatarBool,
		Label:          rm.LabelStr.Get(ctx),
		Description:    rm.DescriptionStr.Get(ctx),
	}
}
