package enum

import (
	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium-icons/icon/icons"
)

type SortIconDirection string

const (
	SORTASCENDING  SortIconDirection = "asc"
	SORTDESCENDING SortIconDirection = "desc"
	SORTNONE       SortIconDirection = ""
)

func (s SortIconDirection) String() string {
	return string(s)
}

func SortDirectionFromBool(value bool) SortIconDirection {
	if value {
		return SORTASCENDING
	} else {
		return SORTDESCENDING
	}
}

func SortDirectionFromKey(key string) SortIconDirection {
	switch key {
	case "asc":
		return SORTASCENDING
	case "desc":
		return SORTDESCENDING
	default:
		return SORTNONE
	}
}

func (s SortIconDirection) GetIcon() *icon.Icon {
	switch s {
	case SORTASCENDING:
		return icons.ChevronUp
	case SORTDESCENDING:
		return icons.ChevronDown
	default:
		return icons.ChevronsUpDown
	}
}
