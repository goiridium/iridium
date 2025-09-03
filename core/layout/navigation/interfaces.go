package navigation

import "github.com/asosick/iridium-icons/icon"

type NavigationElement interface {
	GetName() string
	GetSlug() string
	GetGroup() string
	GetOrder() int
	GetIcon() *icon.Icon
	GetSubPages() []NavigationElement
}
