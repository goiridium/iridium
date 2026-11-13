package panel

import (
	"strings"

	"github.com/goiridium/iridium/core/context/ctxPanel"
	"github.com/goiridium/iridium/core/page/panel/IPanel"
	"github.com/goiridium/iridium/core/routes"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/network/wrapper"
	"github.com/iridiumgo/iridium-icons/icon"
)

// PanelNavLink renders a sidebar link that navigates to an arbitrary URL
// without owning a route or a backing page. It satisfies IPanel.IPanelItem so
// it can be mixed with pages, resources, and navigation groups. The link keeps
// the panel's URL prefix unless FullURL() is set, in which case the destination
// is used verbatim (e.g. an external site or an already-prefixed path).
type PanelNavLink struct {
	*IPanel.PanelNavElement
	destination string
	fullURL     bool
}

func NewPanelNavLink(name string, url string) *PanelNavLink {
	link := &PanelNavLink{
		PanelNavElement: IPanel.NewPanelNavElement(name, routes.Slugify(name)),
		destination:     normalizeDestination(url),
	}
	link.Navigable = true
	return link
}

// normalizeDestination keeps the destination slash-prefixed (matching the
// framework's slug convention) so the panel prefix concatenates cleanly. Full
// URLs and FullURL()-opted destinations are left untouched.
func normalizeDestination(url string) string {
	if url == "" || url[0] == '/' {
		return url
	}
	if strings.Contains(url, "://") {
		return url
	}
	return "/" + url
}

// FullURL uses this link's destination verbatim instead of prefixing the panel
// path. Use it for external links ("https://…") or already-absolute paths.
// Absolute external destinations are rendered as browser-native links so HTMX
// does not try to fetch them into the current panel.
func (l *PanelNavLink) FullURL(on ...bool) *PanelNavLink {
	l.fullURL = len(on) == 0 || on[0]
	return l
}

func (l *PanelNavLink) IsFullURL() bool {
	return l.fullURL
}

// URL overrides the link's destination. Relative destinations are prefixed
// with the panel path unless FullURL() is set.
func (l *PanelNavLink) URL(value string) *PanelNavLink {
	l.destination = normalizeDestination(value)
	return l
}

func (l *PanelNavLink) GetNavigationDestination() string {
	return l.destination
}

// RegisterRoutes is a no-op: the link targets a route owned elsewhere (or
// externally) and registers nothing itself.
func (l *PanelNavLink) RegisterRoutes(mux wrapper.IMux) {}

// IsPanelGroupChild allows navigation links to organize beneath navigation-only
// groups without implying that the link owns a page or route.
func (l *PanelNavLink) IsPanelGroupChild() {}

func (l *PanelNavLink) NavLabel(value string) *PanelNavLink {
	tools.SetFieldValue(&l.NavigationLabelStr, value)
	return l
}

func (l *PanelNavLink) NavTooltip(value string) *PanelNavLink {
	l.SetNavigationTooltip(value)
	return l
}

func (l *PanelNavLink) NavGroup(value string) *PanelNavLink {
	tools.SetFieldValue(&l.NavigationGroupStr, value)
	return l
}

func (l *PanelNavLink) NavIcon(value *icon.Icon) *PanelNavLink {
	tools.SetFieldValue(&l.NavigationIconObj, value)
	return l
}

func (l *PanelNavLink) NavOrder(value int) *PanelNavLink {
	tools.SetFieldValue(&l.NavigationOrderInt, value)
	return l
}

func (l *PanelNavLink) NavHidden(on ...bool) *PanelNavLink {
	tools.SetFieldValue(&l.NavigationVisibleBool, len(on) > 0 && !on[0])
	return l
}

// NavLabelFn is a callback alias for NavLabel. It is evaluated
// each time the navigation bar is (re)built for a request, e.g. on a full page
// load or an explicit navigation refresh swap.
func (l *PanelNavLink) NavLabelFn(fn func(ctx *ctxPanel.PanelPage) string) *PanelNavLink {
	tools.SetFieldValue(&l.NavigationLabelStr, fn)
	return l
}

// NavTooltipFn is a callback alias for NavTooltip.
func (l *PanelNavLink) NavTooltipFn(fn func(ctx *ctxPanel.PanelPage) string) *PanelNavLink {
	tools.SetFieldValue(&l.NavigationTooltipStr, fn)
	return l
}

// NavGroupFn is a callback alias for NavGroup.
func (l *PanelNavLink) NavGroupFn(fn func(ctx *ctxPanel.PanelPage) string) *PanelNavLink {
	tools.SetFieldValue(&l.NavigationGroupStr, fn)
	return l
}

// NavIconFn is a callback alias for NavIcon.
func (l *PanelNavLink) NavIconFn(fn func(ctx *ctxPanel.PanelPage) *icon.Icon) *PanelNavLink {
	tools.SetFieldValue(&l.NavigationIconObj, fn)
	return l
}

// NavOrderFn is a callback alias for NavOrder.
func (l *PanelNavLink) NavOrderFn(fn func(ctx *ctxPanel.PanelPage) int) *PanelNavLink {
	tools.SetFieldValue(&l.NavigationOrderInt, fn)
	return l
}

// NavHiddenFn is a callback alias for NavHidden.
func (l *PanelNavLink) NavHiddenFn(fn func(ctx *ctxPanel.PanelPage) bool) *PanelNavLink {
	tools.SetFieldValue(&l.NavigationVisibleBool, func(ctx *ctxPanel.PanelPage) bool { return !fn(ctx) })
	return l
}

// NavVisible explicitly shows this link in the sidebar. Visible is the default.
func (l *PanelNavLink) NavVisible(on ...bool) *PanelNavLink {
	tools.SetFieldValue(&l.NavigationVisibleBool, len(on) == 0 || on[0])
	return l
}

// NavVisibleFn is a callback alias for NavVisible, evaluated per request.
func (l *PanelNavLink) NavVisibleFn(fn func(ctx *ctxPanel.PanelPage) bool) *PanelNavLink {
	tools.SetFieldValue(&l.NavigationVisibleBool, fn)
	return l
}
