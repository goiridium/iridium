package navigation

import "github.com/asosick/iridium-icons/icon"

type NavigationGroup interface {
	NavigationElement
	GetNavGroup() string
	GetNavSubPages() []NavigationElement
}

type NavigationElement interface {
	GetNavName() string
	GetNavSlug() string
	GetNavOrder() int
	GetNavIcon() *icon.Icon
	IsVisible() bool
}
