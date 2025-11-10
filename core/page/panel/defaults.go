package panel

import (
	"net/url"

	"github.com/iridiumgo/iridium/_app/models"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver/database"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/notification"
)

// We need some way to figure out the default redirect here.
// It's possible we should rethink the data as well. We're passing in the true form
// data here that then needs to be parsed out to get rid of the '+' separators so
// it can actually be bound to a model...
// I'll come back to this later. This isn't required, its more-so so we can
// allow users to just call defaults.CreatePage() and have it completely wired for them

func NewCreatePage[T any](f *form.FormDefinition[T]) *PanelFormPage[T] {
	return NewPanelFormPage[T]("Create", "/create", f).
		ActionCallback(
			func(ctx *context.FormSubmitContext[T], data url.Values) error {
				data = form.ParseFormToGorilla(data)

				model, err := form.FormValuesToType[models.Appointment](data)
				if err != nil {
					return err
				}
				err = database.DB.Create(&model).Error
				if err != nil {
					return err
				}
				notification.NewNotification("Created appointment!").
					Send(ctx.Writer)
				ctx.HXRedirect("/appointments")
				return nil
			})
}
