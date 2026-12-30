package resources

import (
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page"
	"github.com/goiridium/iridium/core/page/pages"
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

// NewFeedbackForm is the dialog of the modern panel's user menu, for
// modern_sidebar.spec.ts.
func NewFeedbackForm() *form.FormDefinitionResolvable[City] {
	return form.New[City](nil).
		Schema(fields.NewInput[City]("Notes").Label("Feedback")).
		Action(func(*ctxform.FormSubmit[City]) error { return nil })
}
