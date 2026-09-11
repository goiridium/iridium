package enum

import (
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium-icons/icon/icons"
)

type SortIconDirection string

const (
	SortDirectionAscending  SortIconDirection = "asc"
	SortDirectionDescending SortIconDirection = "desc"
	SortDirectionNone       SortIconDirection = ""
)

func (s SortIconDirection) String() string {
	return string(s)
}

func SortDirectionFromBool(value bool) SortIconDirection {
	if value {
		return SortDirectionAscending
	} else {
		return SortDirectionDescending
	}
}

func SortDirectionFromKey(key string) SortIconDirection {
	switch key {
	case "asc":
		return SortDirectionAscending
	case "desc":
		return SortDirectionDescending
	default:
		return SortDirectionNone
	}
}

func (s SortIconDirection) GetIcon() *icon.Icon {
	switch s {
	case SortDirectionAscending:
		return icons.ChevronUp
	case SortDirectionDescending:
		return icons.ChevronDown
	default:
		return icons.ChevronsUpDown
	}
}
