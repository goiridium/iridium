package appointments

import (
	"github.com/iridiumgo/iridium/_app/models"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver/database"
	"github.com/iridiumgo/iridium/core/driver/drivers"
	"github.com/iridiumgo/iridium/core/enum"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/page/panel"
)

func NewViewPage() page.IPanelPage {
	d := drivers.NewGormDriver[models.Appointment](database.DB)
	return panel.NewPanelFormRecordPage[models.Appointment]("view", "/{id}/view", GetAppointmentForm(), d).
		TitleFn(func(ctx *context.PanelPageRecordContext[models.Appointment]) string {
			return "View Appointment #" + ctx.Model.Title
		}).
		HeaderActions(
			actions.NewRecordActionResolvable[models.Appointment]("hello").
				LabelFn(func(ctx *context.PanelPageRecordContext[models.Appointment]) string {
					return "Action for " + ctx.Model.Title
				}).
				Callback(func(ctx *context.PanelPageRecordContext[models.Appointment]) {
					logger.Warn("In here!")
				}),
		).
		CanAccess(func(ctx *context.PanelPageRecordContext[models.Appointment]) bool {
			return true
		}).
		ContentSize(enum.PageSize12Xl)
}
