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
//	app, err := iridium.NewApp(cfg)
//	if err != nil {
//		log.Fatal(err)
//	}
//	mux := http.NewServeMux()
//	err = app.RegisterPanels(panels.NewAdminPanel(mux)).Serve(mux)
func NewAdminPanel(mux *http.ServeMux) *panel.Panel {
	p := panel.New(mux).
		ID("admin").
		Path("admin").
		PanelItems(
			example.GetDefaultDashboard(),
		).
		// Every route of the panel, the login page included: recovery from
		// panics, the security headers and CSRF protection. Iridium mounts no
		// middleware on its own. config.CSPMode needs
		// SecurityHeadersCSP in place of SecurityHeaders: it gives each
		// request the nonce that mode needs and sends the policy. Without it
		// htmx refuses to run and nothing in the panel responds.
		Middleware(
			middleware.Recovery,
			middleware.SecurityHeaders,
			middleware.CSRF,
		).
		PanelMiddleware(
			middleware.Compression,
			middleware.Spa,
			middleware.ErrorPages,
		)

	// Authentication: nothing in this panel asks users to sign in yet. Before
	// adding resources, give the app's config a guard, which says who is
	// signed in: sessionguard.New(users) signs users in with a password, where
	// users is a user.Provider that finds your user model (it implements
	// user.IUser). Then enable these two lines. They serve a login page at
	// /admin/login and send everyone who is not signed in there;
	// core/page/example/login.go shows how that page signs users in.
	// RequireUserAccount also keeps active users signed in: each request
	// they make renews the session for the config's SessionMaxAge (8 hours)
	// once half has passed, up to a day after sign-in. Change that on the
	// guard:
	// sessionguard.New(users).MaxLifetime(7 * 24 * time.Hour), or NoRefresh().
	//
	// p.StandalonePages(example.UserLoginPage())
	// p.AuthMiddleware(middleware.RequireUserAccount)

	return p
}
`
