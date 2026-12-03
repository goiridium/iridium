package defaults

import (
	"net/http"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/internal/registry"
)

func RegisterDefaultOthers() {
	fields()

	registry.RegisterContextFactory[*pages.PanelFormPage[user.IUser], *ctxpanel.PanelPage](
		resolvers.FormPanelPageResolver, func(w http.ResponseWriter, r *http.Request, v *pages.PanelFormPage[user.IUser]) (*ctxpanel.PanelPage, error) {
			return &ctxpanel.PanelPage{
				Context: ctxbase.NewContext(r, w),
			}, nil
		},
	)

}
