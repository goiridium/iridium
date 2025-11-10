package appointments

import (
	"net/url"

	"github.com/iridiumgo/iridium/_app/models"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver/database"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/notification"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/page/panel"
)

func NewCreatePage() page.IPanelPage {
	return panel.NewPanelFormPage[models.Appointment]("Create", "/create", GetAppointmentForm().
		ActionCallback(func(ctx *context.FormSubmitContext[models.Appointment], data url.Values) error {
			logger.Info("In action callback! %v", data)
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
		}),
	)
}
