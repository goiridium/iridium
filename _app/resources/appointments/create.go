package appointments

import (
	"github.com/iridiumgo/iridium/_app/models"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver/database"
	"github.com/iridiumgo/iridium/core/notification"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/page/panel"
)

func NewCreatePage() page.IPanelPage {
	return panel.NewPanelFormPage[models.Appointment]("Create", "/create", GetAppointmentForm().
		ActionCallback(func(model *models.Appointment, ctx *context.FormSubmitContext[models.Appointment]) error {
			err := database.DB.Create(model).Error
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
