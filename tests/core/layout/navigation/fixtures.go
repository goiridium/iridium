package navigation

import (
	"github.com/asosick/iridium-icons/icon"

	"github.com/asosick/iridium/core/layout/navigation"
)

// Satisifies navigaiton.NavigationElement interface
type navElement struct {
	Order    int
	Group    string
	Name     string
	Slug     string
	Icon     *icon.Icon
	SubLinks []navigation.NavigationElement
}

func (n *navElement) GetName() string {
	return n.Name
}

func (n *navElement) GetSlug() string {
	return n.Slug
}

func (n *navElement) GetGroup() string {
	return n.Group
}

func (n *navElement) GetSubPages() []navigation.NavigationElement {
	return n.SubLinks
}

func (n *navElement) GetOrder() int {
	return n.Order
}

func (n *navElement) GetIcon() *icon.Icon {
	return n.Icon
}
