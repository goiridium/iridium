package panel

import (
	"strings"

	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/core/page/panel/IPanel"
	"github.com/iridiumgo/iridium/core/routes"
	"github.com/iridiumgo/iridium/network/wrapper"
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
func (l *PanelNavLink) FullURL() *PanelNavLink {
	l.fullURL = true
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

func (l *PanelNavLink) NavigationLabel(value string) *PanelNavLink {
	l.NavigationLabelStr = value
	return l
}

func (l *PanelNavLink) NavigationTooltip(value string) *PanelNavLink {
	l.SetNavigationTooltip(value)
	return l
}

func (l *PanelNavLink) NavigationGroup(value string) *PanelNavLink {
	l.NavigationGroupStr = value
	return l
}

func (l *PanelNavLink) NavigationIcon(value *icon.Icon) *PanelNavLink {
	l.NavigationIconObj = value
	return l
}

func (l *PanelNavLink) NavigationOrder(value int) *PanelNavLink {
	l.NavigationOrderInt = value
	return l
}

func (l *PanelNavLink) NavigationHidden() *PanelNavLink {
	l.NavigationVisibleBool = false
	return l
}
