package navigation

import "github.com/asosick/iridium-icons/icon"

type NavigationGroup interface {
	NavigationElement
	GetGroup() string
	GetSubPages() []NavigationElement
}

type NavigationElement interface {
	GetName() string
	GetSlug() string
	GetOrder() int
	GetIcon() *icon.Icon
}
