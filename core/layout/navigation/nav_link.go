package navigation

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium-icons/icon"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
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
	return bootstrap.MustResolveTypedView(views.NavLink, nl)
}
