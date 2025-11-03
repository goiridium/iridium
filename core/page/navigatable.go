package page

import (
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/core/page/util"
)

type Navigable struct {
	NavGroupVisible bool
	NavGroupStr     string
	NavOrderInt     int
	NavSlug         string
	NavName         string
	NavIcon         *icon.Icon
}

func (n Navigable) GetNavName() string {
	return n.NavName
}

func (n Navigable) GetNavSlug() string {
	return util.CleanSlug(n.NavSlug)
}

func (n Navigable) GetNavOrder() int {
	return n.NavOrderInt
}

func (n Navigable) GetNavIcon() *icon.Icon {
	return n.NavIcon
}

func (n Navigable) GetNavGroup() string {
	return n.NavGroupStr
}

func (n Navigable) IsVisible() bool {
	return n.NavGroupVisible
}
