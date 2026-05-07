package form

// ModalSize controls the rendered width of the modal dialog.  Maps to a
// CSS class on .modal-dialog so styling stays in core.css and the Go side
// only deals in semantic sizes.
//
// Default (empty / "") behaves as ModalSizeMedium — keeps existing
// callers unchanged when they upgrade.
type ModalSize string

const (
	ModalSizeSmall  ModalSize = "sm"
	ModalSizeMedium ModalSize = "md"
	ModalSizeLarge  ModalSize = "lg"
	// ModalSizeXLarge is roughly 2/3 viewport width — useful for forms
	// dense enough to need a multi-column grid (record-edit modals
	// especially).
	ModalSizeXLarge ModalSize = "xl"
	// ModalSizeFull lets the dialog fill the viewport with a small
	// margin.  For quasi-page-style modals.
	ModalSizeFull ModalSize = "full"
)

// String returns the size token used in the class name (`modal-size-<x>`).
// The empty string is returned for ModalSize zero so the templ can fall
// through to its default styling.
func (m ModalSize) String() string {
	return string(m)
}

// ModalHeader is the title + description block that the modal-form
// wrapper view renders above a form when that form is being served as
// the body of a modal dialog (set by ActionResolvable.ModalForm).
//
// History note for future readers: this used to be called ModalChrome
// and carried two extra fields (SubmitLabel, Size) that were silently
// dead after later refactors:
//
//   - Submit-button label became a generic FormConcrete.SubmitLabelStr
//     so any form can customize it without touching modal types.
//   - Modal size travels via a `data-modal-size` attribute on the action
//     button so the JS can apply the size class BEFORE the htmx swap
//     fires (avoids a "first frame" reflow).  No need for the size to
//     also live on the form-side struct.
//
// What's left is exactly what the wrapper view renders — title and
// (optional) description.  Renaming to ModalHeader makes it match.
type ModalHeader struct {
	Title       string
	Description string
}
