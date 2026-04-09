package navigation

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/page/panel/IPanel"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
)

type NavLinkGroup struct {
	Group    string
	Order    int
	Link     *NavLink
	SubLinks []*NavLink
}

func NewNavLinkGroup(prefix string, navEle IPanel.IPanelNavElement) *NavLinkGroup {
	subLinks := make([]*NavLink, 0)
	for _, navEle := range navEle.GetSubPages() {
		if navEle != nil && navEle.IsVisible() {
			subLinks = append(subLinks, NewNavLink(prefix, navEle))
		}
	}

	return &NavLinkGroup{
		Group:    navEle.GetNavGroup(),
		Order:    navEle.GetNavOrder(),
		Link:     NewNavLink(prefix, navEle),
		SubLinks: subLinks,
	}
}

func (nlc *NavLinkGroup) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.NavLinkGroup, nlc)
}

func (ml *NavLinkGroup) HasSubLinks() bool {
	return len(ml.SubLinks) > 0
}

func (ml *NavLinkGroup) HasOneVisibleSubLink() bool {
	invisible := false
	for _, x := range ml.SubLinks {
		invisible = invisible || x.Visible
	}
	return invisible
}
