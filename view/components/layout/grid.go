package layout

import "github.com/asosick/iridium/core/field/layout"

type Grid struct {
	layout.ConcreteGrid
}

func NewGrid(u layout.ConcreteGrid) *Grid {
	return &Grid{
		ConcreteGrid: u,
	}
}
