package templates

const AdminPanelTemplate = `package panels

import (
	"net/http"

	"github.com/goiridium/iridium/core/page/example"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/network/middleware"
)

// NewAdminPanel builds the admin panel, served under /admin. Serve it from
// your main, with a config that sets AppKey, AppEncryptionKey and AppEnv:
//
//	mux := http.NewServeMux()
//	err := iridium.NewIridiumApp(cfg).RegisterPanels(panels.NewAdminPanel(mux)).Serve(mux)
func NewAdminPanel(mux *http.ServeMux) *panel.Panel {
	p := panel.NewPanel(mux).
		ID("admin").
		Path("admin").
		PanelItems(
			example.GetDefaultDashboard(),
		).
		// Every route of the panel, the login page included: recovery from
		// panics, the security headers and CSRF protection. Iridium mounts no
		// middleware on its own. config.CSPMode needs
		// SecurityHeadersMiddleware in place of SecurityHeaders: it gives each
		// request the nonce that mode needs and sends the policy. Without it
		// htmx refuses to run and nothing in the panel responds.
		Middleware(
			middleware.RecoveryMiddleware,
			middleware.SecurityHeaders,
			middleware.CSRFMiddleware,
		).
		PanelMiddleware(
			middleware.Compression,
			middleware.Spa,
			middleware.ErrorPages,
		)

	// Authentication: nothing in this panel asks users to sign in yet. Before
	// adding resources, register your user model (it implements user.IUser)
	// with user.RegisterType[YourUser](), then enable these two lines. They
	// serve a login page at /admin/login and send everyone who is not signed
	// in there; core/page/example/login.go shows how that page signs users in.
	//
	// p.StandalonePages(example.UserLoginPage())
	// p.AuthMiddleware(middleware.RequireUserAccount)

	return p
}
`
