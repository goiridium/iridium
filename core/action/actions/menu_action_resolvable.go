package actions

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium-icons/icon"
	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/attributes/shortcuts"
	"github.com/goiridium/iridium/core/blocks/config"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/net"
	coreroutes "github.com/goiridium/iridium/core/routes"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/network/routes"
)

type MenuActionResolvable[Context ctxbase.CustomContext, T core.Model] struct {
	ActionResolvable[Context, Context, T]
	GroupNameStr tools.Resolvable[Context, string]
	// Children are the items of this action's submenu (see Submenu). An
	// action with children is a trigger: it opens the submenu and runs
	// nothing itself.
	Children []*MenuActionResolvable[Context, T]
}

func NewMenuAction[Context ctxbase.CustomContext, T core.Model](name string) *MenuActionResolvable[Context, T] {
	RegisterMenuResolvers[T]()
	RegisterPanelMenuAction[T]()
	RegisterTableMenuAction[T]()
	return &MenuActionResolvable[Context, T]{
		ActionResolvable: *NewAction[Context, T](name, resolvers.MenuResolver, routes.DefaultMenuActionPrefix),
	}
}

// Copy overrides the promoted ActionResolvable.Copy so a copied menu action
// keeps its GroupNameStr, its submenu and concrete *MenuActionResolvable type.
// The promoted version would otherwise return a plain *ActionResolvable and
// silently drop the menu grouping. A copied trigger gets copies of its items,
// whose routes answer to the copy (see Submenu).
func (mar *MenuActionResolvable[Context, T]) Copy() *MenuActionResolvable[Context, T] {
	c := &MenuActionResolvable[Context, T]{
		ActionResolvable: *mar.ActionResolvable.copyFields(),
		GroupNameStr:     mar.GroupNameStr,
	}
	c.rebindRoutes()
	if mar.HasSubmenu() {
		children := make([]*MenuActionResolvable[Context, T], len(mar.Children))
		for i, child := range mar.Children {
			children[i] = child.Copy()
		}
		c.setSubmenuItems(children)
	}
	return c
}

func (mar *MenuActionResolvable[Context, T]) Callback(fn func(ctx Context) error) *MenuActionResolvable[Context, T] {
	mar.refuseOnTrigger("Callback")
	mar.ActionResolvable.Callback(fn)
	return mar
}

// Authorize is ActionResolvable.Authorize: a submenu's items answer to the
// trigger's check as well as their own.
func (mar *MenuActionResolvable[Context, T]) Authorize(fn func(ctx Context) (auth.Response, error)) *MenuActionResolvable[Context, T] {
	mar.ActionResolvable.Authorize(fn)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) Label(label string) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.LabelStr, label)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) LabelFn(label func(ctx Context) (string, error)) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.LabelStr, label)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) Tooltip(tip string) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.TooltipStr, tip)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) TooltipFn(fn func(ctx Context) (string, error)) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.TooltipStr, fn)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) Icon(icon *icon.Icon) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.IconObj, icon)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) IconFn(icon func(ctx Context) (*icon.Icon, error)) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.IconObj, icon)
	return mar
}

// Shortcut binds a key to this item, as an action's Shortcut does. It answers
// with the menu open or shut: a row menu's on the row that has focus, the user
// menu's anywhere in the panel. On an item with a Submenu the key opens the
// submenu, and the menu first if it is shut.
func (mar *MenuActionResolvable[Context, T]) Shortcut(shortcut string) *MenuActionResolvable[Context, T] {
	s := shortcuts.NewShortcut(shortcut)
	tools.SetFieldValue(&mar.ButtonObj.ShortcutObj, s)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) ShortcutFn(shortcut func(ctx Context) (string, error)) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.ShortcutObj, tools.MapFn(shortcut, shortcuts.NewShortcut))
	return mar
}

func (mar *MenuActionResolvable[Context, T]) Disabled(on ...bool) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.DisabledBool, len(on) == 0 || on[0])
	return mar
}

func (mar *MenuActionResolvable[Context, T]) DisabledFn(disabled func(ctx Context) (bool, error)) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.DisabledBool, disabled)
	return mar
}

// Hidden leaves the menu item out and refuses the action's routes (its
// callback and modal form) with 403.
func (mar *MenuActionResolvable[Context, T]) Hidden(on ...bool) *MenuActionResolvable[Context, T] {
	mar.ActionResolvable.Hidden(on...)
	return mar
}

// HiddenFn is a callback alias for Hidden. It is checked on every request to
// the action's routes as well as when the menu renders.
func (mar *MenuActionResolvable[Context, T]) HiddenFn(fn func(ctx Context) (bool, error)) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.HiddenBool, fn)
	return mar
}

// HideShortcut does not display the shortcut inside the button
func (mar *MenuActionResolvable[Context, T]) HideShortcut(on ...bool) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.HideShortcutBool, len(on) == 0 || on[0])
	return mar
}

// HideShortcutFn is a callback alias for HideShortcut
func (mar *MenuActionResolvable[Context, T]) HideShortcutFn(hideShortcut func(ctx Context) (bool, error)) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.HideShortcutBool, hideShortcut)
	return mar
}

// Attributes sets html attributes on the menu item. As on an action, they win
// over the attributes Iridium sets to run it, and a class joins the item's own
// classes.
func (mar *MenuActionResolvable[Context, T]) Attributes(attributes templ.Attributes) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.AttributesMap, map[string]any(attributes))
	return mar
}

// AttributesFn is a callback alias for Attributes
func (mar *MenuActionResolvable[Context, T]) AttributesFn(attributes func(ctx Context) (templ.Attributes, error)) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.AttributesMap, tools.MapFn(attributes, func(attributes templ.Attributes) map[string]any { return attributes }))
	return mar
}

// Primary sets the button style to Primary.
func (mar *MenuActionResolvable[Context, T]) Primary() *MenuActionResolvable[Context, T] {
	mar.ActionResolvable.Primary()
	return mar
}

// Secondary sets the button style to Secondary.
func (mar *MenuActionResolvable[Context, T]) Secondary() *MenuActionResolvable[Context, T] {
	mar.ActionResolvable.Secondary()
	return mar
}

// Destructive sets the button style to Destructive: in a menu the item is
// coloured as a danger. The other styles look the same in a menu.
func (mar *MenuActionResolvable[Context, T]) Destructive() *MenuActionResolvable[Context, T] {
	mar.ActionResolvable.Destructive()
	return mar
}

// Outline sets the button style to Outline.
func (mar *MenuActionResolvable[Context, T]) Outline() *MenuActionResolvable[Context, T] {
	mar.ActionResolvable.Outline()
	return mar
}

// Ghost sets the button style to Ghost.
func (mar *MenuActionResolvable[Context, T]) Ghost() *MenuActionResolvable[Context, T] {
	mar.ActionResolvable.Ghost()
	return mar
}

// Link sets the button style to Link.
func (mar *MenuActionResolvable[Context, T]) Link() *MenuActionResolvable[Context, T] {
	mar.ActionResolvable.Link()
	return mar
}

// Style allows you to supply a config.ButtonStyle to the button.
func (mar *MenuActionResolvable[Context, T]) Style(style config.ButtonStyle) *MenuActionResolvable[Context, T] {
	mar.ActionResolvable.Style(style)
	return mar
}

// StyleFn is the callback alias for Style.
func (mar *MenuActionResolvable[Context, T]) StyleFn(style func(ctx Context) (config.ButtonStyle, error)) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.StyleStr, style)
	return mar
}

// Small sets the button size to Small. A menu item has one size, so it changes
// nothing in a menu.
func (mar *MenuActionResolvable[Context, T]) Small() *MenuActionResolvable[Context, T] {
	mar.ActionResolvable.Small()
	return mar
}

// Medium sets the button size to Medium. A menu item has one size, so it changes
// nothing in a menu.
func (mar *MenuActionResolvable[Context, T]) Medium() *MenuActionResolvable[Context, T] {
	mar.ActionResolvable.Medium()
	return mar
}

// Large sets the button size to Large. A menu item has one size, so it changes
// nothing in a menu.
func (mar *MenuActionResolvable[Context, T]) Large() *MenuActionResolvable[Context, T] {
	mar.ActionResolvable.Large()
	return mar
}

// Size allows you to supply a config.ButtonSize to the button. A menu item has
// one size, so it changes nothing in a menu.
func (mar *MenuActionResolvable[Context, T]) Size(size config.ButtonSize) *MenuActionResolvable[Context, T] {
	mar.ActionResolvable.Size(size)
	return mar
}

// SizeFn is the callback alias for Size.
func (mar *MenuActionResolvable[Context, T]) SizeFn(size func(ctx Context) (config.ButtonSize, error)) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.SizeStr, size)
	return mar
}

// SetSlugResolver overrides how this menu action's route slug is resolved.
func (mar *MenuActionResolvable[Context, T]) SetSlugResolver(resolver coreroutes.SlugResolverConfig) *MenuActionResolvable[Context, T] {
	mar.ActionResolvable.SetSlugResolver(resolver)
	for _, child := range mar.Children {
		child.SetSlugResolver(resolver)
	}
	return mar
}

// GroupName assigns this action to a named menu group.
func (mar *MenuActionResolvable[Context, T]) GroupName(name string) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.GroupNameStr, name)
	return mar
}

// GroupNameFn resolves the menu group name for this action.
func (mar *MenuActionResolvable[Context, T]) GroupNameFn(fn func(ctx Context) (string, error)) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.GroupNameStr, fn)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) RequiresConfirmation(on ...bool) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.RequiresConfirmationBool, len(on) == 0 || on[0])
	return mar
}

func (mar *MenuActionResolvable[Context, T]) RequiresConfirmationFn(requiresConfirmation func(ctx Context) (bool, error)) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.RequiresConfirmationBool, requiresConfirmation)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) ConfirmationMessage(message string) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.ConfirmationMessageStr, message)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) ConfirmationMessageFn(message func(ctx Context) (string, error)) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.ConfirmationMessageStr, message)
	return mar
}

// ConfirmationTitle defines the title of a confirmation modal when using RequiresConfirmation.
// Without one, it asks the action's label: "Delete?".
func (mar *MenuActionResolvable[Context, T]) ConfirmationTitle(title string) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.ConfirmationTitleStr, title)
	return mar
}

// ConfirmationTitleFn is a callback alias for ConfirmationTitle
func (mar *MenuActionResolvable[Context, T]) ConfirmationTitleFn(title func(ctx Context) (string, error)) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.ConfirmationTitleStr, title)
	return mar
}

// ConfirmationButtonLabel sets the label of a confirmation modal's confirm button when using RequiresConfirmation.
// Without one, it is the action's label.
func (mar *MenuActionResolvable[Context, T]) ConfirmationButtonLabel(label string) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.ConfirmationButtonLabelStr, label)
	return mar
}

// ConfirmationButtonLabelFn is a callback alias for ConfirmationButtonLabel
func (mar *MenuActionResolvable[Context, T]) ConfirmationButtonLabelFn(label func(ctx Context) (string, error)) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.ConfirmationButtonLabelStr, label)
	return mar
}

// ModalTitle sets the title rendered above the form when this action opens
// a modal sub-form (see ModalForm).
func (mar *MenuActionResolvable[Context, T]) ModalTitle(title string) *MenuActionResolvable[Context, T] {
	mar.modalTitle = title
	mar.applyModalChromeIfRegistered()
	return mar
}

// ModalDescription sets the descriptive subtitle rendered under the modal
// title. See ModalTitle for resolution-time behaviour.
func (mar *MenuActionResolvable[Context, T]) ModalDescription(description string) *MenuActionResolvable[Context, T] {
	mar.modalDescription = description
	mar.applyModalChromeIfRegistered()
	return mar
}

// ModalSubmitLabel sets the text on the submit button of the form
// rendered inside this action's modal. Routes onto the form's
// SubmitLabelStr (a generic form concern) rather than onto the modal
// header - see net.SubmitLabelConfigurable for the rationale.
func (mar *MenuActionResolvable[Context, T]) ModalSubmitLabel(label string) *MenuActionResolvable[Context, T] {
	mar.modalSubmitLabel = label
	mar.applyModalChromeIfRegistered()
	return mar
}

// ModalTitleFn is the per-request variant of ModalTitle.
func (mar *MenuActionResolvable[Context, T]) ModalTitleFn(fn func(ctx Context) (string, error)) *MenuActionResolvable[Context, T] {
	mar.ActionResolvable.ModalTitleFn(fn)
	return mar
}

// ModalDescriptionFn is the per-request variant of ModalDescription.
func (mar *MenuActionResolvable[Context, T]) ModalDescriptionFn(fn func(ctx Context) (string, error)) *MenuActionResolvable[Context, T] {
	mar.ActionResolvable.ModalDescriptionFn(fn)
	return mar
}

// ModalSubmitLabelFn is the per-request variant of ModalSubmitLabel.
func (mar *MenuActionResolvable[Context, T]) ModalSubmitLabelFn(fn func(ctx Context) (string, error)) *MenuActionResolvable[Context, T] {
	mar.ActionResolvable.ModalSubmitLabelFn(fn)
	return mar
}

// ModalSize sets the rendered width of the modal when using a ModalForm.
func (mar *MenuActionResolvable[Context, T]) ModalSize(size config.ModalSize) *MenuActionResolvable[Context, T] {
	mar.modalSize = size
	mar.applyModalChromeIfRegistered()
	return mar
}

// ModalSM sets the size of the modal to be small.
func (mar *MenuActionResolvable[Context, T]) ModalSM() *MenuActionResolvable[Context, T] {
	return mar.ModalSize(config.ModalSizeSmall)
}

// ModalMD sets the size of the modal to be medium.
func (mar *MenuActionResolvable[Context, T]) ModalMD() *MenuActionResolvable[Context, T] {
	return mar.ModalSize(config.ModalSizeMedium)
}

// ModalLG sets the size of the modal to be large.
func (mar *MenuActionResolvable[Context, T]) ModalLG() *MenuActionResolvable[Context, T] {
	return mar.ModalSize(config.ModalSizeLarge)
}

// ModalXL sets the size of the modal to be extra-large.
func (mar *MenuActionResolvable[Context, T]) ModalXL() *MenuActionResolvable[Context, T] {
	return mar.ModalSize(config.ModalSizeXLarge)
}

// ModalFull sets the size of the modal to be full-width.
func (mar *MenuActionResolvable[Context, T]) ModalFull() *MenuActionResolvable[Context, T] {
	return mar.ModalSize(config.ModalSizeFull)
}

// ModalForm registers a form to render inside a modal when this action's
// button is clicked. The form is registered as a sub-actionable under the
// action's slug; HTMX fetches the form HTML into #modal-content via the
// HTMX attributes set on the action's button (see action_resolvers.go).
func (mar *MenuActionResolvable[Context, T]) ModalForm(definition net.ModalFormDefinition) *MenuActionResolvable[Context, T] {
	mar.refuseOnTrigger("ModalForm")
	mar.ActionResolvable.ModalForm(definition)
	return mar
}

// applyModalChromeIfRegistered forwards the currently-stashed modal
// title / description / submit-label / size onto the registered form.
// Called any time one of those values (or the form itself) is set, so
// callers can supply them in any order.
//
// Title and description go through net.ModalConfigurable. Submit label
// goes through net.SubmitLabelConfigurable independently - they're
// separate interfaces because submit-label isn't modal-specific (any
// form may want a custom button label).
func (mar *MenuActionResolvable[Context, T]) applyModalChromeIfRegistered() {
	mar.ActionResolvable.applyModalChromeIfRegistered()
}

// URL makes the menu item a link to url; see ActionResolvable.URL.
func (mar *MenuActionResolvable[Context, T]) URL(url string) *MenuActionResolvable[Context, T] {
	mar.refuseOnTrigger("URL")
	mar.ActionResolvable.URL(url)
	return mar
}

// URLFn is URL with the address worked out per request.
func (mar *MenuActionResolvable[Context, T]) URLFn(fn func(ctx Context) (string, error)) *MenuActionResolvable[Context, T] {
	mar.refuseOnTrigger("URLFn")
	mar.ActionResolvable.URLFn(fn)
	return mar
}

// OpenInNewTab opens the menu item's URL in a new tab.
func (mar *MenuActionResolvable[Context, T]) OpenInNewTab(on ...bool) *MenuActionResolvable[Context, T] {
	mar.ActionResolvable.OpenInNewTab(on...)
	return mar
}

// Other

// Resolve returns the menu entry for ctx, or nil when its action can't be
// resolved. A submenu trigger resolves its items too, and is left out when
// none of them is shown.
func (rma *MenuActionResolvable[Context, T]) Resolve(ctx Context) *MenuActionConcrete {
	resolved := rma.ActionResolvable.Resolve(ctx)
	if resolved == nil {
		return nil
	}
	concrete := &MenuActionConcrete{
		IActionConcrete: resolved,
		GroupNameStr:    rma.GroupNameStr.Get(ctx),
	}
	if len(rma.Children) == 0 || isHiddenMenuAction(concrete) {
		return concrete
	}
	for _, child := range rma.Children {
		if item := child.Resolve(ctx); item != nil && !isHiddenMenuAction(item) {
			concrete.Children = append(concrete.Children, item)
		}
	}
	if len(concrete.Children) == 0 {
		return nil
	}
	return concrete
}
