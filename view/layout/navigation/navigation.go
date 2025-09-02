package navigation

import "github.com/asosick/iridium-icons/icon"

type NavigationConfig struct {
	URLPrefix string
	Links     []MenuLink
}

type LinkConfig struct {
	Order int
	Label string
	URL   string
	Icon  *icon.Icon
}

type MenuLink struct {
	Group    string
	Order    int
	Link     LinkConfig
	SubLinks []LinkConfig
}

func (ml *MenuLink) HasSubLinks() bool {
	return len(ml.SubLinks) > 0
}
