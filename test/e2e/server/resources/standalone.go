package resources

import (
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/core/table/tableactions"
)

// NewStandaloneContactPage is a standalone page, served at the panel's path
// without its chrome, with the default view. Its form sends a toast, then
// reloads the page as a form does by default after a save.
func NewStandaloneContactPage() page.IPage {
	contact := form.New[City](nil).
		Schema(fields.NewInput[City]("Name").Label("Your name")).
		Action(func(ctx *ctxform.FormSubmit[City]) error {
			notification.New("Message received").Success().Send(ctx)
			return nil
		})
	return pages.NewStandaloneFormPage[City]("Contact", "contact", contact)
}

// NewStandaloneNotesPage is a standalone page with a table of the notes: one of
// a row's actions opens a form, and the other asks first.
func NewStandaloneNotesPage() page.IPage {
	source := slicedriver.New(&notes, &notesMu)
	return pages.NewStandaloneTablePage[Note]("Notes", "notes", table.New[Note](source).
		Columns(columns.NewText[Note]("Title")).
		RowActions(
			tableactions.NewRowAction[Note]("rename").Label("Rename").
				ModalForm(form.New[Note](source).Schema(fields.NewInput[Note]("Title"))),
			tableactions.NewRowAction[Note]("pin").Label("Pin").RequiresConfirmation().
				Callback(func(ctx *ctxtable.TableRowAction[Note]) error {
					notification.New(ctx.Model.Title + " is pinned").Success().Send(ctx)
					return nil
				}),
		))
}

// NewStandaloneNotePage is a standalone page with the form of a note, which
// asks before it is saved, and tells whoever else has the note open.
func NewStandaloneNotePage() page.IPage {
	return pages.NewStandaloneFormPage[Note]("Note", "note/{id}", form.New[Note](slicedriver.New(&notes, &notesMu)).
		ID("standalone-note").
		RequiresConfirmation().
		ConfirmationMessage("Everyone can read this note.").
		WarnOnRecordChange().
		Schema(fields.NewInput[Note]("Title")))
}

// NewFeedbackForm is the dialog of the modern panel's user menu, for
// modern_sidebar.spec.ts.
func NewFeedbackForm() *form.FormDefinitionResolvable[City] {
	return form.New[City](nil).
		Schema(fields.NewInput[City]("Notes").Label("Feedback")).
		Action(func(*ctxform.FormSubmit[City]) error { return nil })
}
