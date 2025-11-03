package appointments

import (
	"github.com/iridiumgo/iridium/_app/models"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/page/panel"
)

func NewCreatePage() page.IPanelPage {
	return panel.NewPanelFormPage[models.Appointment]("Create", "/appointments/create", GetAppointmentForm())
}
