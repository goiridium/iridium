package defaults

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/auth/user"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/page/panel"
)

func RegisterDefaultOthers() {
	fields()

	bootstrap.RegisterContextFactory[*panel.PanelFormPage[user.IUser], *ctxPanel.PanelPage](
		resolvers.FormPanelPageResolver, func(w http.ResponseWriter, r *http.Request, v *panel.PanelFormPage[user.IUser]) (*ctxPanel.PanelPage, error) {
			return &ctxPanel.PanelPage{
				Context: context.NewContext(r, w),
			}, nil
		},
	)

}
