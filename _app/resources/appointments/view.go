package appointments

import (
	"github.com/iridiumgo/iridium/_app/models"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/page/panel"
)

func NewViewPage() page.IPanelPage {
	return panel.NewPanelFormPage[models.Appointment]("view", "/appointments/{id}/view", GetAppointmentForm()).
		SlugResolver(form.IdSlugResolver).
		Title("Appointment").
		Description("View appointment").
		HeaderActions(
			actions.NewActionResolvable[*context.PanelPageContext]("hello").Callback(func(ctx *context.PanelPageContext) {
				logger.Warn("In here!")
			}),
		)
}
