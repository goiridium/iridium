package navigation

import (
	"github.com/a-h/templ"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/views"
	"github.com/asosick/iridium/core/util"
)

/*
	Navigation requirements.
	1. Show pages and resources raw
	2. Allow sub-navigation to other pages beneath each page and resource
	3. GroupStr resource and pages if required.
*/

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
	return util.UnwrapComponent(bootstrap.ResolveTypedView[NavLink](views.NavLinkGroup, nlc))
}

func (ml *NavLinkGroup) HasSubLinks() bool {
	return len(ml.SubLinks) > 0
}
