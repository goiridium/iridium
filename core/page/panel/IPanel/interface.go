package IPanel

import (
	"hash/fnv"

	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/core/action/traits"
	"github.com/iridiumgo/iridium/core/attributes/shortcuts"
	"github.com/iridiumgo/iridium/core/page"
	"github.com/iridiumgo/iridium/core/routes"
	"github.com/iridiumgo/iridium/core/widget"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type IPanelPage interface {
	page.IPage
	IPanelNavElement
	GetHeaderWidgets() []widget.IWidgetResolvable
	GetFooterWidgets() []widget.IWidgetResolvable
	GetCarrier() *traits.Actionable
}

// IPanelNavGroup is a navigation-only container. It owns child page
// registration and navigation metadata, but does not expose a page route.
type IPanelNavGroup interface {
	IPanelNavElement
	RegisterRoutes(mux wrapper.IMux)
}

type IPanelNavElement interface {
	GetName() string
	GetSlug() string
	GetNavOrder() int
	GetNavIcon() *icon.Icon
	GetNavGroup() string
	GetNavTooltip() string
	HasNavTooltip() bool
	IsVisible() bool
	// IsTabVisible reports whether this page should appear in the sub-page tab
	// strip. Independent of IsVisible (sidebar), so a page can be shown in the
	// sidebar but hidden from tabs, or vice versa.
	IsTabVisible() bool
	GetNavigationTabShortcut() *shortcuts.Shortcut
	IsNavigationTabShortcutHidden() bool
	GetSubPages() []IPanelPage
	GetSubPageNavs() []IPanelNavElement
	GetPageTabs() []IPanelNavElement
	SetPageTabs([]IPanelNavElement)
}

type PanelNavElement struct {
	NavVisible      bool
	Navigable       bool
	TabVisible      bool
	NavGroupStr     string
	NavOrderInt     int
	NavSlug         string
	NavName         string
	NavIcon         *icon.Icon
	NavTooltip      string
	NavTooltipSet   bool
	TabShortcut     *shortcuts.Shortcut
	HideTabShortcut bool
	SubPages        []IPanelPage
	// PageTabs is the shared list of nav elements rendered as tabs at the top
	// of a parent page and any of its sub-pages. The list typically contains
	// the parent followed by each sub-page so visitors can switch between
	// related pages without going through the side nav.
	PageTabs []IPanelNavElement
}

func NewPanelNavElement(name string, slug string) *PanelNavElement {
	return &PanelNavElement{
		NavName:     name,
		NavSlug:     slug,
		NavOrderInt: hashNameToOrder(name),
		SubPages:    make([]IPanelPage, 0),
		NavVisible:  true,
		Navigable:   true,
		TabVisible:  true,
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

func (n *PanelNavElement) GetNavTooltip() string {
	return n.NavTooltip
}

func (n *PanelNavElement) HasNavTooltip() bool {
	return n.NavTooltipSet
}

func (n *PanelNavElement) SetNavigationTooltip(tooltip string) {
	n.NavTooltip = tooltip
	n.NavTooltipSet = true
}

func (n *PanelNavElement) IsVisible() bool {
	return n.NavVisible
}

func (n *PanelNavElement) IsNavigable() bool {
	return n.Navigable
}

func (n *PanelNavElement) IsTabVisible() bool {
	return n.TabVisible
}

func (n *PanelNavElement) GetNavigationTabShortcut() *shortcuts.Shortcut {
	return n.TabShortcut
}

func (n *PanelNavElement) SetNavigationTabShortcut(shortcut string) {
	n.TabShortcut = shortcuts.NewShortcut(shortcut)
}

func (n *PanelNavElement) IsNavigationTabShortcutHidden() bool {
	return n.HideTabShortcut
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

// GetPageTabs returns the list of nav elements that should be rendered as
// page-level tabs at the top of this page. See PageTabs for details.
func (n *PanelNavElement) GetPageTabs() []IPanelNavElement {
	return n.PageTabs
}

// SetPageTabs replaces the tab list rendered at the top of this page.
// Called when a parent registers its sub-pages so each tab participant shares
// the same tab list.
func (n *PanelNavElement) SetPageTabs(tabs []IPanelNavElement) {
	n.PageTabs = tabs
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
