package navigation

import (
	"github.com/a-h/templ"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/core/util"
)

/*
	Navigation requirements.
	1. Show pages and resources raw
	2. Allow sub-navigation to other pages beneath each page and resource
	3. Group resource and pages if required.
*/

type NavLinkGroup struct {
	Group    string
	Order    int
	Link     *NavLink
	SubLinks []*NavLink
}

func NewNavLinkGroup(navEle NavigationElement) *NavLinkGroup {
	subLinks := make([]*NavLink, 0)
	for _, navEle := range navEle.GetSubPages() {
		subLinks = append(subLinks, NewNavLink(navEle))
	}

	return &NavLinkGroup{
		Group:    navEle.GetGroup(),
		Order:    navEle.GetOrder(),
		Link:     NewNavLink(navEle),
		SubLinks: subLinks,
	}
}

func (nlc *NavLinkGroup) Component() templ.Component {
	return util.UnwrapComponent(bootstrap.ResolveTypedView[NavLink](bootstrap.NavLinkGroup, nlc))
}

func (ml *NavLinkGroup) HasSubLinks() bool {
	return len(ml.SubLinks) > 0
}
