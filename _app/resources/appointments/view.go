package appointments

import (
	"fmt"
	"math/rand"

	"github.com/iridiumgo/iridium/_app/models"
	"github.com/iridiumgo/iridium/core/action/actions"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/logger"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/page/panel"
)

func NewViewPage() page.IPanelPage {
	return panel.NewPanelFormPage[models.Appointment]("view", "/appointments/{id}/view", GetAppointmentForm()).
		TitleFn(func(ctx *context.PanelPageContext) string {
			return fmt.Sprintf("%d", rand.Int())
		}).
		HeaderActions(
			actions.NewActionResolvable[*context.PanelPageContext]("hello").Callback(func(ctx *context.PanelPageContext) {
				logger.Warn("In here!")
			}),
		)
}
