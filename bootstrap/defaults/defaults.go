package defaults

import (
	"net/http"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/page/panel"
)

func RegisterDefaultOthers() {
	fields()

	bootstrap.RegisterContextFactory[*panel.PanelFormPage[auth.IUser], *context.PanelPage](
		resolvers.FormPanelPageResolver, func(w http.ResponseWriter, r *http.Request, v *panel.PanelFormPage[auth.IUser]) (*context.PanelPage, error) {
			return &context.PanelPage{
				Context: context.NewContext(r, w),
			}, nil
		},
	)

}
