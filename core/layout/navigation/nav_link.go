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

func (nl *NavLink) Component() templ.Component {
	return util.UnwrapComponent(bootstrap.ResolveTypedView[NavLink](bootstrap.NavLink, nl))
}
