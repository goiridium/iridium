package appointments

import (
	"github.com/iridiumgo/iridium/_app/models"
	"github.com/iridiumgo/iridium/core/driver/gormdriver"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/page/panel"
)

func NewEditPage() page.IPanelPage {
	return panel.NewPanelFormRecordPage[models.Appointment]("Edit", "/{id}/edit", GetAppointmentForm(), gormdriver.Get[models.Appointment]())
}
