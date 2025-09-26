package navigation

import "github.com/iridiumgo/iridium-icons/icon"

type INavigationGroup interface {
	INavigationElement
	GetNavGroup() string
	GetNavSubPages() []INavigationElement
}

type INavigationElement interface {
	GetNavName() string
	GetNavSlug() string
	GetNavOrder() int
	GetNavIcon() *icon.Icon
	IsVisible() bool
}
