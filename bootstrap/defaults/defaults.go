package defaults

import (
	"net/http"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/context"
	"github.com/goiridium/iridium/core/context/ctxPanel"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/internal/registry"
)

func RegisterDefaultOthers() {
	fields()

	registry.RegisterContextFactory[*pages.PanelFormPage[user.IUser], *ctxPanel.PanelPage](
		resolvers.FormPanelPageResolver, func(w http.ResponseWriter, r *http.Request, v *pages.PanelFormPage[user.IUser]) (*ctxPanel.PanelPage, error) {
			return &ctxPanel.PanelPage{
				Context: context.NewContext(r, w),
			}, nil
		},
	)

}
