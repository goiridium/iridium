package IPanel

import (
	"hash/fnv"

	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/routes"
	"github.com/iridiumgo/iridium/core/widget"
)

type IPanelPage interface {
	page.IPage
	IPanelNavElement
	GetHeaderWidgets() []widget.IWidgetResolvable
	GetCarrier() *traits.Actionable
}

type IPanelNavElement interface {
	GetName() string
	GetSlug() string
	GetNavOrder() int
	GetNavIcon() *icon.Icon
	GetNavGroup() string
	IsVisible() bool
	GetSubPages() []IPanelPage
	GetSubPageNavs() []IPanelNavElement
}

type PanelNavElement struct {
	NavVisible  bool
	NavGroupStr string
	NavOrderInt int
	NavSlug     string
	NavName     string
	NavIcon     *icon.Icon
	SubPages    []IPanelPage
}

func NewPanelNavElement(name string, slug string) *PanelNavElement {
	return &PanelNavElement{
		NavName:     name,
		NavSlug:     slug,
		NavOrderInt: hashNameToOrder(name),
		SubPages:    make([]IPanelPage, 0),
		NavVisible:  true,
	}
}

func (n *PanelNavElement) GetName() string {
	return n.NavName
}

func (n *PanelNavElement) GetSlug() string {
	return routes.Slugify(n.NavSlug)
}

func (n *PanelNavElement) GetNavOrder() int {
	return n.NavOrderInt
}

func (n *PanelNavElement) GetNavIcon() *icon.Icon {
	return n.NavIcon
}

func (n *PanelNavElement) GetNavGroup() string {
	return n.NavGroupStr
}

func (n *PanelNavElement) IsVisible() bool {
	return n.NavVisible
}

func (n *PanelNavElement) GetSubPages() []IPanelPage {
	return n.SubPages
}
func (n *PanelNavElement) GetSubPageNavs() []IPanelNavElement {
	var out []IPanelNavElement
	for _, p := range n.SubPages {
		out = append(out, p.(IPanelNavElement))
	}
	return out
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
