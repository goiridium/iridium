package enum

type Color string

const (
	Primary     Color = "primary"
	Secondary   Color = "secondary"
	Destructive Color = "destructive"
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

func (s SortIconDirection) GetIcon() string {
	switch s {
	case SORTASCENDING:
		return "chevron-up"
	case SORTDESCENDING:
		return "chevron-down"
	default:
		return "chevrons-up-down"
	}
}

type BaseCrudPageType string

const (
	CreatePage BaseCrudPageType = "create"
	EditPage   BaseCrudPageType = "edit"
	ViewPage   BaseCrudPageType = "view"
)

func (s BaseCrudPageType) String() string {
	return string(s)
}
