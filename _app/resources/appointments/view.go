package appointments

import (
	"github.com/iridiumgo/iridium/_app/models"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/page/panel"
)

func NewViewPage() page.IPanelPage {
	return panel.NewPanelFormPage[models.Appointment]("view", "/appointments/{id}/view", GetAppointmentForm()).
		SlugResolver(form.IdSlugResolver).
		Title("Appointment").
		Description("View appointment")
}
