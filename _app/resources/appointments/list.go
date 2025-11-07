package appointments

import (
	"github.com/iridiumgo/iridium/_app/models"
	"github.com/iridiumgo/iridium/bootstrap/auth/gate"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/page/panel"
)

func NewListPage() page.IPanelPage {
	gate.DefineSimpleGate("list", func(ctx context.CustomContext) bool {
		logger.Debug("list gate gate has run")
		return ctx.UserPtr().GetId() == 1
	})

	return panel.NewPanelTablePage[models.Appointment]("view", "/appointments", GetAppointmentTable()).
		Title("Appointments").
		Description("List of appointments").
		CanAccess(func(ctx *context.PanelPageContext) bool {
			return gate.Can(ctx, "list")
		})
}
