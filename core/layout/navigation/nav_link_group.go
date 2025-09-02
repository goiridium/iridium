package navigation

import (
	"github.com/a-h/templ"

	"github.com/asosick/iridium/bootstrap"
	"github.com/asosick/iridium/core/util"
)

type NavLinkGroup struct {
	Group    string
	Order    int
	Link     NavLink
	SubLinks []NavLink
}

func (nlc *NavLinkGroup) Component() templ.Component {
	return util.UnwrapComponent(bootstrap.ResolveTypedView[NavLink](bootstrap.NavLinkGroup, nlc))
}

func (ml *NavLinkGroup) HasSubLinks() bool {
	return len(ml.SubLinks) > 0
}
