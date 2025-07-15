package enum

type Color string

const (
	Primary     Color = "primary"
	Secondary   Color = "secondary"
	Destructive Color = "destructive"
)

type SortIconDirection string

const (
	SORTASCENDING  SortIconDirection = "chevron-up"
	SORTDESCENDING SortIconDirection = "chevron-down"
	SORTNONE       SortIconDirection = "chevrons-up-down"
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
