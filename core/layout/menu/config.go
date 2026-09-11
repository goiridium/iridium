package menu

type MenuOffset string

const (
	MenuOffsetBottom      MenuOffset = "bottom"
	MenuOffsetBottomStart MenuOffset = "bottom-start"
	MenuOffsetBottomEnd   MenuOffset = "bottom-end"

	MenuOffsetTop      MenuOffset = "top"
	MenuOffsetTopStart MenuOffset = "top-start"
	MenuOffsetTopEnd   MenuOffset = "top-end"

	MenuOffsetLeft      MenuOffset = "left"
	MenuOffsetLeftStart MenuOffset = "start"
	MenuOffsetLeftEnd   MenuOffset = "end"

	MenuOffsetRight      MenuOffset = "right"
	MenuOffsetRightStart MenuOffset = "right-start"
	MenuOffsetRightEnd   MenuOffset = "right-end"
)

func (m MenuOffset) String() string {
	return string(m)
}
