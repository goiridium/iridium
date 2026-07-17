package navigation

import (
	"sort"
	"strings"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/page/panel/IPanel"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
)

// NavLinkGroup is a node in the sidebar navigation tree. It is recursive: each
// SubGroup is itself a NavLinkGroup, so the sidebar can render arbitrarily deep
// nesting (a page → sub-pages → sub-sub-pages …). A group with no SubGroups
// renders as a plain leaf link; a group with SubGroups renders as a collapsible
// (full mode) or a cascading flyout (mini mode).
type NavLinkGroup struct {
	Group     string
	Order     int
	Link      *NavLink
	SubGroups []*NavLinkGroup
}

func NewNavLinkGroup(prefix string, navEle IPanel.IPanelNavElement) *NavLinkGroup {
	return newNavLinkGroup(prefix, navEle, 0)
}

func newNavLinkGroup(prefix string, navEle IPanel.IPanelNavElement, depth int) *NavLinkGroup {
	subGroups := make([]*NavLinkGroup, 0)
	for _, sub := range navEle.GetNavigationChildren() {
		if sub != nil && sub.IsNavigationVisible() {
			// Recurse through pages and navigation-only groups at any depth.
			subGroups = append(subGroups, newNavLinkGroup(prefix, sub, depth+1))
		}
	}

	return &NavLinkGroup{
		Group:     navEle.GetNavigationGroup(),
		Order:     navEle.GetNavigationOrder(),
		Link:      newNavLink(prefix, navEle, depth),
		SubGroups: subGroups,
	}
}

func (nlc *NavLinkGroup) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.NavLinkGroup, nlc)
}

func (ml *NavLinkGroup) HasSubLinks() bool {
	return len(ml.SubGroups) > 0
}

// SubURLs returns the URLs of every descendant link at any depth. Used to mark
// an ancestor as the "active" branch when one of its descendants is the current
// page.
func (ml *NavLinkGroup) SubURLs() []string {
	out := make([]string, 0, len(ml.SubGroups))
	for _, sub := range ml.SubGroups {
		if sub.Link.Navigable {
			out = append(out, sub.Link.URL)
		}
		out = append(out, sub.SubURLs()...)
	}
	return out
}

// Sort orders this group's direct children by Order and recurses so the whole
// subtree is ordered.
func (ml *NavLinkGroup) Sort() {
	sort.Slice(ml.SubGroups, func(a, b int) bool {
		if ml.SubGroups[a].Order != ml.SubGroups[b].Order {
			return ml.SubGroups[a].Order < ml.SubGroups[b].Order
		}
		return strings.ToLower(ml.SubGroups[a].Link.Name) < strings.ToLower(ml.SubGroups[b].Link.Name)
	})
	for _, sub := range ml.SubGroups {
		sub.Sort()
	}

	if ml.Link.NavigateToFirstChild {
		if destination := ml.firstNavigableURL(); destination != "" {
			ml.Link.URL = destination
			ml.Link.Navigable = true
		}
	}
}

func (ml *NavLinkGroup) firstNavigableURL() string {
	for _, sub := range ml.SubGroups {
		if sub.Link.Navigable {
			return sub.Link.URL
		}
		if destination := sub.firstNavigableURL(); destination != "" {
			return destination
		}
	}
	return ""
}
