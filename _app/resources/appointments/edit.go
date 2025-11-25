package appointments

import (
	"github.com/iridiumgo/iridium/_app/models"
	"github.com/iridiumgo/iridium/core/driver/database"
	"github.com/iridiumgo/iridium/core/driver/drivers"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/page/panel"
)

func NewEditPage() page.IPanelPage {
	return panel.NewPanelFormRecordPage[models.Appointment]("Edit", "/{id}/edit", GetAppointmentForm(), drivers.NewGormDriver[models.Appointment](database.DB))
}
