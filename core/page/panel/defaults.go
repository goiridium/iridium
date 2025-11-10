package panel

import (
	"net/url"

	"github.com/iridiumgo/iridium/_app/models"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver/database"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/notification"
)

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
