package ctxbase

import (
	"net/url"
	"path"
	"strings"
)

// ReturnPage is the page a login page sends the user back to once they have
// signed in: the ?return= that middleware.RequireUserAccount adds when it
// sends a guest to the login page, if that is a local path within the panel.
// A form posted from the login page carries the page's URL in
// HX-Current-Url, whose ?return= counts too. ok is false when there is no
// page to go back to, or it would leave the panel:
//
//	if page, ok := ctx.ReturnPage(); ok {
//		ctx.HardRedirectRaw(page)
//		return nil
//	}
//	ctx.HardRedirect("/")
func (a *Context) ReturnPage() (page string, ok bool) {
	raw := a.Request.URL.Query().Get("return")
	if raw == "" {
		if current := a.Request.Header.Get("HX-Current-Url"); current != "" {
			if u, err := url.Parse(current); err == nil && (u.Host == "" || u.Host == a.Request.Host) {
				raw = u.Query().Get("return")
			}
		}
	}
	return panelPage(raw, a.PanelPath())
}

// panelPage reports whether page is a local path within the panel at
// panelPath, so that sending the browser there can't take it off the site or
// out of the panel.
func panelPage(page, panelPath string) (string, bool) {
	panelPath = strings.TrimSuffix(panelPath, "/")
	if page == "" || panelPath == "" || !strings.HasPrefix(page, "/") || strings.HasPrefix(page, "//") || strings.Contains(page, `\`) {
		return "", false
	}
	u, err := url.Parse(page)
	if err != nil || u.Scheme != "" || u.Host != "" || u.User != nil || u.Opaque != "" {
		return "", false
	}
	// Dot segments, plain or escaped, would leave the panel once the browser
	// resolves them.
	if clean := path.Clean(u.Path); clean != u.Path && clean+"/" != u.Path {
		return "", false
	}
	if u.Path != panelPath && !strings.HasPrefix(u.Path, panelPath+"/") {
		return "", false
	}
	return page, true
}
