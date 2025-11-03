package appointments

import (
	"github.com/iridiumgo/iridium/_app/models"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/page/panel"
)

func NewViewPage() page.IPanelPage {
	return panel.NewPanelFormPage[models.Appointment]("view", "/appointments/view/{id}", GetAppointmentForm())
}
