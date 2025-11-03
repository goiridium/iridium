package page

import (
	"github.com/iridiumgo/iridium-icons/icon"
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
	// Handle special case of exact roots.
	if n.NavSlug == "/{$}" {
		return "/"
	}
	return n.NavSlug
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
