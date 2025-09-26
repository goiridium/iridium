package navigation

import (
	"github.com/iridiumgo/iridium-icons/icon"

	"github.com/iridiumgo/iridium/core/layout/navigation"
)

// Satisifies navigaiton.INavigationElement interface
type navElement struct {
	Visible  bool
	Order    int
	Group    string
	Name     string
	Slug     string
	Icon     *icon.Icon
	SubLinks []navigation.INavigationElement
}

func (n *navElement) GetNavName() string {
	return n.Name
}

func (n *navElement) GetNavSlug() string {
	return n.Slug
}

func (n *navElement) GetNavOrder() int {
	return n.Order
}

func (n *navElement) GetNavSubPages() []navigation.INavigationElement {
	return n.SubLinks
}

func (n *navElement) GetNavIcon() *icon.Icon {
	return n.Icon
}

func (n *navElement) GetNavGroup() string {
	return n.Group
}

func (n *navElement) IsVisible() bool {
	return n.Visible
}
