package navigation

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
)

type NavLinkGroup struct {
	Group    string
	Order    int
	Link     *NavLink
	SubLinks []*NavLink
}

func NewNavLinkGroup(prefix string, navEle INavigationGroup) *NavLinkGroup {
	subLinks := make([]*NavLink, 0)
	for _, navEle := range navEle.GetNavSubPages() {
		subLinks = append(subLinks, NewNavLink(prefix, navEle))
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
