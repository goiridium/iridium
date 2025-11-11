package page

import (
	"hash/fnv"

	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/core/page/util"
)

type Navigable struct {
	NavGroupVisible bool
	NavGroupStr     string
	NavOrderInt     int
	NavSlug         string
	NavName         string
	NavIcon         *icon.Icon
}

func NewNavigable(name string, slug string) *Navigable {
	return &Navigable{
		NavName:     name,
		NavSlug:     slug,
		NavOrderInt: hashNameToOrder(name),
	}
}

func (n Navigable) GetNavName() string {
	return n.NavName
}

func (n Navigable) GetNavSlug() string {
	return util.CleanSlug(n.NavSlug)
}

func (n Navigable) GetNavOrder() int {
	return n.NavOrderInt
}

func (n Navigable) GetNavIcon() *icon.Icon {
	return n.NavIcon
}

func (n Navigable) GetNavGroup() string {
	return n.NavGroupStr
}

func (n Navigable) IsVisible() bool {
	return n.NavGroupVisible
}

// hashNameToOrder produces a deterministic integer value based on the name within the range of 1000 - 2000
// the point of this is to sort all pages in a default manner so they don't keep changing values if a user
// hasn't specified their order. Users should specify page orders from 0 - 999
func hashNameToOrder(name string) int {
	h := fnv.New32a()
	_, err := h.Write([]byte(name))
	if err != nil {
		return 1500 // Default fallback
	}
	// Produces a stable number between 1000 and 1999
	return 1000 + int(h.Sum32()%1000)
}
