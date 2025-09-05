package navigation

import (
	"github.com/a-h/templ"
	"github.com/asosick/iridium-icons/icon"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/bootstrap/views"
	"github.com/asosick/iridium/core/util"
)

type NavLink struct {
	Order int
	Name  string
	URL   string
	Icon  *icon.Icon
}

func NewNavLink(prefix string, navEle INavigationElement) *NavLink {
	return &NavLink{
		Order: navEle.GetNavOrder(),
		Name:  navEle.GetNavName(),
		URL:   prefix + navEle.GetNavSlug(),
		Icon:  navEle.GetNavIcon(),
	}
}

func (nl *NavLink) Component() templ.Component {
	return util.UnwrapComponent(bootstrap.ResolveTypedView[NavLink](views.NavLink, nl))
}
