package navigation

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/context/ctxPanel"
	"github.com/goiridium/iridium/core/page/panel/IPanel"
	"github.com/goiridium/iridium/core/routes"
	"github.com/iridiumgo/iridium-icons/icon"

	"github.com/goiridium/iridium/bootstrap/views"
	"github.com/goiridium/iridium/internal/registry"
)

type NavLink struct {
	Order     int
	Name      string
	Key       string
	URL       string
	External  bool
	Icon      *icon.Icon
	Tooltip   string
	Depth     int
	Visible   bool
	Navigable bool
	// Locked marks a nav element whose access gate (CanAccess) resolved false
	// for the current request. It stays visible in the sidebar but renders
	// greyed out and cannot be navigated to.
	Locked               bool
	NavigateToFirstChild bool
	// routeParams names the route values ({team}) the destination is filled
	// from, whether or not this request could fill them.
	routeParams []string
}

// NewNavLink builds a sidebar leaf. Pass a panel page context to resolve
// request-aware metadata; omitting it preserves the legacy static behavior.
func NewNavLink(prefix string, navEle IPanel.IPanelNavElement, contexts ...*ctxPanel.PanelPage) *NavLink {
	var ctx *ctxPanel.PanelPage
	if len(contexts) > 0 {
		ctx = contexts[0]
	}
	return newNavLink(prefix, navEle, 0, ctx)
}

func newNavLink(prefix string, navEle IPanel.IPanelNavElement, depth int, ctx *ctxPanel.PanelPage) *NavLink {
	return newNavLinkWithConcrete(prefix, navEle, depth, ctx, IPanel.ResolveNavElementConcrete(navEle, ctx))
}

func newNavLinkWithConcrete(prefix string, navEle IPanel.IPanelNavElement, depth int, ctx *ctxPanel.PanelPage, concrete *IPanel.PanelNavElementConcrete) *NavLink {
	navigable := true
	if element, ok := navEle.(interface{ IsNavigable() bool }); ok {
		navigable = element.IsNavigable()
	}
	navigateToFirstChild := false
	if element, ok := navEle.(interface{ ShouldNavigateToFirstChild() bool }); ok {
		navigateToFirstChild = element.ShouldNavigateToFirstChild()
	}
	tooltip := concrete.Tooltip
	if !concrete.HasTooltip {
		tooltip = concrete.Label
	}
	url := ""
	external := false
	var routeParams []string
	key := prefix + navEle.GetSlug()
	if navigable {
		destination := navEle.GetSlug()
		if element, ok := navEle.(interface{ GetNavigationDestination() string }); ok {
			destination = element.GetNavigationDestination()
		}
		if element, ok := navEle.(interface{ IsFullURL() bool }); ok && element.IsFullURL() {
			url = destination
			external = isExternalURL(destination)
		} else {
			routeParams = routes.ParameterNames(destination)
			if resolved, ok := resolveNavRoute(destination, ctx); ok {
				url = prefix + resolved
			} else {
				navigable = false
			}
		}
	}
	return &NavLink{
		Order:                concrete.Order,
		Name:                 concrete.Label,
		Key:                  key,
		URL:                  url,
		External:             external,
		Icon:                 concrete.Icon,
		Tooltip:              tooltip,
		Depth:                depth,
		Visible:              concrete.Visible,
		Navigable:            navigable,
		Locked:               concrete.Locked,
		NavigateToFirstChild: navigateToFirstChild,
		routeParams:          routeParams,
	}
}

// resolveNavRoute fills a destination's route parameters ({team}) from the
// request the navigation is built for. A destination the request cannot fill
// has no URL: linking the pattern itself would lead nowhere.
func resolveNavRoute(destination string, ctx *ctxPanel.PanelPage) (string, bool) {
	if !strings.Contains(destination, "{") {
		return destination, true
	}
	var request *http.Request
	if ctx != nil {
		request = ctx.GetRequest()
	}
	resolved, err := routes.Resolve(destination, request)
	if err != nil {
		return "", false
	}
	return resolved, true
}

// isExternalURL identifies destinations that must be left to the browser's
// normal navigation instead of being fetched into the current panel.
func isExternalURL(value string) bool {
	parsed, err := url.Parse(value)
	if err != nil {
		return false
	}
	return parsed.IsAbs() || parsed.Host != ""
}

func (nl *NavLink) Component() templ.Component {
	return registry.MustResolveTypedView(views.NavLink, nl)
}
