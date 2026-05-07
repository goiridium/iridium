package form

// ModalChrome is the optional title / description / submit-label decoration
// that gets rendered around a form when it's served as the body of a modal
// dialog (typically by an Action's ModalForm() registration).
//
// When non-nil on a FormConcrete, the form view will emit a <header> with
// the title + description above the form and use SubmitLabel for the
// submit button instead of the generic "Submit".  When nil the form
// renders exactly the same as it always has — this struct is purely
// additive and only the action-modal flow populates it.
type ModalChrome struct {
	Title       string
	Description string
	SubmitLabel string
}
