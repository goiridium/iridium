package appointments

import (
	"fmt"

	"github.com/iridiumgo/iridium/_app/models"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/driver/database"
	"github.com/iridiumgo/iridium/core/driver/drivers"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/page/panel"
)

func NewListPage() page.IPanelPage {
	tt := Table("appointments").
		Driver(drivers.NewGormDriver[models.Appointment](database.DB)).
		ClickUrlFn(func(ctx *context.TableRowContext[models.Appointment]) string {
			return "/admin/appointments/" + fmt.Sprint(ctx.Model.ID) + "/view"
		}).
		InfiniteScroll().
		Columns(
			TextColumn("Title").Searchable(),
			TextColumn("StartTime").
				StateFn(func(value string, ctx *context.TableCellContext[models.Appointment]) string {
					return value[:10]
				}),
			TextColumn("EndTime").
				StateFn(func(value string, ctx *context.TableCellContext[models.Appointment]) string {
					return value[:10]
				}),
		)
	return panel.NewPanelTablePage[models.Appointment]("view", "/appointments", tt)
}
