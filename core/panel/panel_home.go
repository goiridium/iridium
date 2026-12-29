package panel

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/goiridium/iridium/core/callbackerr"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/layout/navigation"
	coreNet "github.com/goiridium/iridium/core/net"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/report"
	"github.com/goiridium/iridium/i18n"
)

// registerHome has the panel's root open the first page of its sidebar when
// no page of the panel is there: the logo, an error page's link and a sign-in
// all lead to the root. It comes after every other route of the panel.
func (a *Panel) registerHome() {
	root := &http.Request{Method: http.MethodGet, URL: &url.URL{Path: "/"}}
	if _, pattern := a.subMux.Handler(root); pattern != "" {
		return
	}
	a.generateStack().Auth.HandleFunc("GET /{$}", a.openFirstPage)
}

// openFirstPage sends the browser to the first page the sidebar links for the
// request's user, which leaves out the pages hidden from it and those their
// Authorize refuses. Without one the root is not found.
func (a *Panel) openFirstPage(w http.ResponseWriter, r *http.Request) {
	r = callbackerr.Request(r)
	nav := navigation.NewNavBarWithContext(a.path, a.navElements(), ctxpanel.NewPanelPageContext(r, w),
		nil, nil, nil, nil, navigation.NavTopMenu{}, a.navGroupOrder)
	if failed := callbackerr.Err(r.Context()); failed != nil {
		report.Failed(r, "finding the panel's first page", failed)
		i18n.Error(r.Context(), w, coreNet.ErrorTranslationKey(failed), coreNet.ErrorStatus(failed))
		return
	}
	first := ""
	for _, group := range nav.GroupedLinks().Items() {
		if first = a.firstPage(group.Value); first != "" {
			break
		}
	}
	if first == "" {
		i18n.Error(r.Context(), w, "errors.not_found", http.StatusNotFound)
		return
	}
	if r.Header.Get("HX-Request") == "true" {
		ctx := ctxbase.NewContext(r, w)
		ctx.RedirectRaw(first)
		return
	}
	http.Redirect(w, r, first, http.StatusSeeOther)
}

// firstPage returns the address of the first page links lead to, in the
// order the sidebar shows them, or "". A link an app wrote out is not
// followed: it may sign the user out, or lead back here.
func (a *Panel) firstPage(links []*navigation.NavLinkGroup) string {
	for _, entry := range links {
		if link := entry.Link; link.Page && link.Navigable && !link.Locked && strings.Trim(strings.TrimPrefix(link.URL, a.path), "/") != "" {
			return link.URL
		}
		if first := a.firstPage(entry.SubGroups); first != "" {
			return first
		}
	}
	return ""
}

// navElements are the panel's items as the sidebar's builder takes them.
func (a *Panel) navElements() []pages.IPanelNavElement {
	elements := make([]pages.IPanelNavElement, 0, len(a.panelItems))
	for _, item := range a.panelItems {
		elements = append(elements, item)
	}
	return elements
}
