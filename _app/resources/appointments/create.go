package appointments

import (
	"github.com/iridiumgo/iridium/_app/models"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver/gormdriver"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/page/panel"
)

func NewCreatePage() page.IPanelPage {
	return panel.NewPanelFormPage[models.Appointment]("Create", "/create", GetAppointmentForm()).
		Title("Create Appointment").
		Description("Define a new appointment and save it to your database.").
		ActionCallback(func(model *models.Appointment, ctx *context.FormSubmitContext[models.Appointment]) error {
			d := gormdriver.Get[models.Appointment]()
			d.Create(model)
			return nil
		})
}
