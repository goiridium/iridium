package resources

import (
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/field/components"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/page"
	"github.com/goiridium/iridium/core/page/panel"
)

// NewStandaloneContactPage is a standalone page, served at the panel's path
// without its chrome, with the default view. Its form sends a toast, then
// reloads the page as a form does by default after a save.
func NewStandaloneContactPage() page.IPage {
	contact := form.NewForm[City](nil).
		Schema(components.NewInputResolvable[City, string]("Name").Label("Your name")).
		Action(func(ctx *ctxForm.FormSubmit[City]) error {
			notification.New("Message received").Success().Send(ctx)
			return nil
		})
	return panel.NewFormPage[City]("Contact", "contact", contact)
}
