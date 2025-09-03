package navigation

import (
	"github.com/a-h/templ"
	"github.com/asosick/iridium-icons/icon"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/core/util"
)

type NavLink struct {
	Order int
	Label string
	URL   string
	Icon  *icon.Icon
}

func NewNavLink(navEle NavigationElement) *NavLink {
	return &NavLink{
		Order: navEle.GetOrder(),
		Label: navEle.GetName(),
		URL:   navEle.GetSlug(),
		Icon:  navEle.GetIcon(),
	}
}

func (nl *NavLink) Component() templ.Component {
	return util.UnwrapComponent(bootstrap.ResolveTypedView[NavLink](bootstrap.NavLink, nl))
}
