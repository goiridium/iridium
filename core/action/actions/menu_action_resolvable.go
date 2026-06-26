package actions

import (
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/attributes/shortcuts"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/net"
	"github.com/iridiumgo/iridium/core/tools"
	"github.com/iridiumgo/iridium/network/routes"
)

type MenuActionResolvable[Context context.CustomContext, T core.Model] struct {
	ActionResolvable[Context, Context, T]
	TopSeparatorBool    tools.Resolvable[Context, bool]
	BottomSeparatorBool tools.Resolvable[Context, bool]
}

func NewResolvableMenuAction[Context context.CustomContext, T core.Model](name string) *MenuActionResolvable[Context, T] {
	RegisterMenuResolvers[T]()
	RegisterPanelMenuAction[T]()
	RegisterTableMenuAction[T]()
	return &MenuActionResolvable[Context, T]{
		ActionResolvable: *NewActionResolvable[Context, T](name, resolvers.MenuResolver, routes.DefaultMenuActionPrefix),
	}
}

func (mar *MenuActionResolvable[Context, T]) Callback(fn func(ctx Context)) *MenuActionResolvable[Context, T] {
	mar.ActionResolvable.Callback(fn)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) Label(label string) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.LabelStr, label)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) LabelFn(label func(ctx Context) string) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.LabelStr, label)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) Tooltip(tip string) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.TooltipStr, tip)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) TooltipFn(fn func(ctx Context) string) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.TooltipStr, fn)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) Icon(icon *icon.Icon) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.IconObj, icon)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) IconFn(icon func(ctx Context) *icon.Icon) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.IconObj, icon)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) ShortCut(shortcut string) *MenuActionResolvable[Context, T] {
	s := shortcuts.NewShortcut(shortcut)
	tools.SetFieldValue(&mar.ButtonObj.ShortcutObj, s)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) ShortCutFn(shortcut func(ctx Context) string) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.ShortcutObj, func(ctx Context) *shortcuts.Shortcut {
		str := shortcut(ctx)
		s := shortcuts.NewShortcut(str)
		return s
	})
	return mar
}

func (mar *MenuActionResolvable[Context, T]) Disabled(disabled bool) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.DisabledBool, disabled)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) DisabledFn(disabled func(ctx Context) bool) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.DisabledBool, disabled)
	return mar
}

// Hidden hides the button from the front-end. IT DOES NOT PREVENT USERS FROM CALLING THE ROUTE DIRECTLY. THIS IS CLIENT SIDE.
func (mar *MenuActionResolvable[Context, T]) Hidden(bV ...bool) *MenuActionResolvable[Context, T] {
	mar.ActionResolvable.Hidden(bV...)
	return mar
}

// HiddenFn is a callback alias for Hidden
func (mar *MenuActionResolvable[Context, T]) HiddenFn(fn func(ctx Context) bool) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.HiddenBool, fn)
	return mar
}

// HideShortcut does not display the shortcut inside the button
func (mar *MenuActionResolvable[Context, T]) HideShortcut(hideShortcut bool) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.HideShortCutBool, hideShortcut)
	return mar
}

// HideShortcutFn is a callback alias for HideShortcut
func (mar *MenuActionResolvable[Context, T]) HideShortcutFn(hideShortcut func(ctx Context) bool) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.HideShortCutBool, hideShortcut)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) Attributes(attributes map[string]any) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.AttributesMap, attributes)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) AttributesFn(attributes func(ctx Context) map[string]any) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.AttributesMap, attributes)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) TopSeparator() *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.TopSeparatorBool, true)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) TopSeparatorFn(topSeparator func(ctx Context) bool) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.TopSeparatorBool, topSeparator)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) BottomSeparator() *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.BottomSeparatorBool, true)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) BottomSeparatorFn(bottomSeparator func(ctx Context) bool) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.BottomSeparatorBool, bottomSeparator)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) RequiresConfirmation() *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.RequiresConfirmationBool, true)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) RequiresConfirmationFn(requiresConfirmation func(ctx Context) bool) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.RequiresConfirmationBool, requiresConfirmation)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) ConfirmationMessage(message string) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.ConfirmationMessageStr, message)
	return mar
}

func (mar *MenuActionResolvable[Context, T]) ConfirmationMessageFn(message func(ctx Context) string) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.ConfirmationMessageStr, message)
	return mar
}

// ConfirmationTitle defines the title of a confirmation modal when using RequiresConfirmation
func (mar *MenuActionResolvable[Context, T]) ConfirmationTitle(title string) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.ConfirmationTitleStr, title)
	return mar
}

// ConfirmationTitleFn is a callback alias for ConfirmationTitle
func (mar *MenuActionResolvable[Context, T]) ConfirmationTitleFn(title func(ctx Context) string) *MenuActionResolvable[Context, T] {
	tools.SetFieldValue(&mar.ButtonObj.ConfirmationTitleStr, title)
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

// ModalSize sets the rendered width of the modal when using a ModalForm.
func (mar *MenuActionResolvable[Context, T]) ModalSize(size string) *MenuActionResolvable[Context, T] {
	mar.modalSize = size
	mar.applyModalChromeIfRegistered()
	return mar
}

// ModalSm sets the size of the modal to be small.
func (mar *MenuActionResolvable[Context, T]) ModalSm() *MenuActionResolvable[Context, T] {
	return mar.ModalSize("sm")
}

// ModalMd sets the size of the modal to be medium.
func (mar *MenuActionResolvable[Context, T]) ModalMd() *MenuActionResolvable[Context, T] {
	return mar.ModalSize("md")
}

// ModalLg sets the size of the modal to be large.
func (mar *MenuActionResolvable[Context, T]) ModalLg() *MenuActionResolvable[Context, T] {
	return mar.ModalSize("lg")
}

// ModalXl sets the size of the modal to be extra-large.
func (mar *MenuActionResolvable[Context, T]) ModalXl() *MenuActionResolvable[Context, T] {
	return mar.ModalSize("xl")
}

// ModalFull sets the size of the modal to be full-width.
func (mar *MenuActionResolvable[Context, T]) ModalFull() *MenuActionResolvable[Context, T] {
	return mar.ModalSize("full")
}

// ModalForm registers a form to render inside a modal when this action's
// button is clicked. The form is registered as a sub-actionable under the
// action's slug; HTMX fetches the form HTML into #modal-content via the
// data-modal-url attribute set on the action's button (see
// action_resolvers.go).
func (mar *MenuActionResolvable[Context, T]) ModalForm(f net.NetRegisterable) *MenuActionResolvable[Context, T] {
	mar.ActionResolvable.ModalForm(f)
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

// Other

func (rma *MenuActionResolvable[Context, T]) Resolve(ctx Context) *MenuActionConcrete {
	return &MenuActionConcrete{
		IActionConcrete:     rma.ActionResolvable.Resolve(ctx),
		TopSeparatorBool:    rma.TopSeparatorBool.Get(ctx),
		BottomSeparatorBool: rma.BottomSeparatorBool.Get(ctx),
	}
}
