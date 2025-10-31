package appointments

import (
	"fmt"

	"github.com/iridiumgo/iridium/_app/models"
	"github.com/iridiumgo/iridium/core/context"
	new2 "github.com/iridiumgo/iridium/core/page/new"
	"github.com/iridiumgo/iridium/core/page/new/table"
)

func NewViewPage() new2.IPanelPage {
	tt := Table("appointments").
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
	return table.NewTablePageResolvable[models.Appointment]("view", "/view", tt)
}
