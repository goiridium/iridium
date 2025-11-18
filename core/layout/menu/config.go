package menu

type MenuOffSet string

const (
	MenuOffSetBottom      MenuOffSet = "bottom"
	MenuOffSetBottomStart MenuOffSet = "bottom-start"
	MenuOffSetBottomEnd   MenuOffSet = "bottom-end"

	MenuOffSetTop      MenuOffSet = "top"
	MenuOffSetTopStart MenuOffSet = "top-start"
	MenuOffSetTopEnd   MenuOffSet = "top-end"

	MenuOffSetLeft      MenuOffSet = "left"
	MenuOffSetLeftStart MenuOffSet = "start"
	MenuOffSetLeftEnd   MenuOffSet = "end"

	MenuOffSetRight      MenuOffSet = "right"
	MenuOffSetRightStart MenuOffSet = "right-start"
	MenuOffSetRightEnd   MenuOffSet = "right-end"
)

func (m MenuOffSet) String() string {
	return string(m)
}
