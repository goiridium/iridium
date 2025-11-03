package appointments

import (
	"github.com/iridiumgo/iridium/_app/models"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/page/panel"
)

func NewListPage() page.IPanelPage {
	return panel.NewPanelTablePage[models.Appointment]("view", "/appointments", GetAppointmentTable()).
		Title("Appointments").
		Description("List of appointments")
}
