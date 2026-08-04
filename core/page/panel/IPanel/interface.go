package IPanel

import (
	"hash/fnv"
	"net/http"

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
	IPanelItem
	IPanelPageTab
	GetHeaderWidgets() []widget.IWidgetResolvable
	GetFooterWidgets() []widget.IWidgetResolvable
	GetCarrier() *traits.Actionable
	GetSubPages() []IPanelPage
	GetNestedPageGroups() []NestedPageGroup
	CompileRoute(parent string)
	URL(r *http.Request, values ...routes.Value) (string, error)
	GetPageTabs() []IPanelPageTab
	SetPageTabs([]IPanelPageTab)
	IsPanelGroupChild()
}

// NestedPageGroup mounts child-resource pages beneath a stable collection
// segment. Unlike SubPages, nested pages do not join the parent's page tabs.
type NestedPageGroup struct {
	Segment string
	Pages   []IPanelPage
}

// IPanelItem is a top-level item that can be registered with a panel. Pages,
// resources, and navigation-only groups all implement this contract.
type IPanelItem interface {
	IPanelNavElement
	RegisterRoutes(mux wrapper.IMux)
}

// IPanelGroupChild limits navigation-group children to pages, nested groups,
// and route-free navigation links. Resources remain top-level panel items.
type IPanelGroupChild interface {
	IPanelItem
	IsPanelGroupChild()
}

// IPanelNavGroup is a navigation-only container. It owns child items and
// navigation metadata, but does not expose a page route.
type IPanelNavGroup interface {
	IPanelGroupChild
	NestUnder(parentSlug string)
}

type IPanelNavElement interface {
	GetSlug() string
	GetNavigationLabel() string
	GetNavigationOrder() int
	GetNavigationIcon() *icon.Icon
	GetNavigationGroup() string
	GetNavigationTooltip() string
	HasNavigationTooltip() bool
	IsNavigationVisible() bool
	GetNavigationChildren() []IPanelNavElement
}

// IPanelPageTab describes how a panel page appears in its shared page-tab strip.
// It is deliberately separate from sidebar navigation so either surface can be
// configured without changing the other.
type IPanelPageTab interface {
	GetSlug() string
	GetPageTabLabel() string
	GetPageTabOrder() int
	GetPageTabIcon() *icon.Icon
	IsPageTabVisible() bool
	GetPageTabShortcut() *shortcuts.Shortcut
	IsPageTabShortcutHidden() bool
}

type PanelNavElement struct {
	NavigationVisibleBool bool
	Navigable             bool
	NavigationGroupStr    string
	NavigationOrderInt    int
	NavigationSlugStr     string
	NavigationLabelStr    string
	NavigationIconObj     *icon.Icon
	NavigationTooltipStr  string
	NavigationTooltipSet  bool
	NavigationChildren    []IPanelNavElement
}

func NewPanelNavElement(name string, slug string) *PanelNavElement {
	return &PanelNavElement{
		NavigationLabelStr:    name,
		NavigationSlugStr:     slug,
		NavigationOrderInt:    hashNameToOrder(name),
		NavigationChildren:    make([]IPanelNavElement, 0),
		NavigationVisibleBool: true,
		Navigable:             true,
	}
}

func (n *PanelNavElement) GetNavigationLabel() string {
	return n.NavigationLabelStr
}

func (n *PanelNavElement) GetSlug() string {
	return routes.Slugify(n.NavigationSlugStr)
}

func (n *PanelNavElement) GetNavigationOrder() int {
	return n.NavigationOrderInt
}

func (n *PanelNavElement) GetNavigationIcon() *icon.Icon {
	return n.NavigationIconObj
}

func (n *PanelNavElement) GetNavigationGroup() string {
	return n.NavigationGroupStr
}

func (n *PanelNavElement) GetNavigationTooltip() string {
	return n.NavigationTooltipStr
}

func (n *PanelNavElement) HasNavigationTooltip() bool {
	return n.NavigationTooltipSet
}

func (n *PanelNavElement) SetNavigationTooltip(tooltip string) {
	n.NavigationTooltipStr = tooltip
	n.NavigationTooltipSet = true
}

func (n *PanelNavElement) IsNavigationVisible() bool {
	return n.NavigationVisibleBool
}

func (n *PanelNavElement) IsNavigable() bool {
	return n.Navigable
}

func (n *PanelNavElement) GetNavigationChildren() []IPanelNavElement {
	return n.NavigationChildren
}

type PanelPageTab struct {
	PageTabVisibleBool      bool
	PageTabOrderInt         int
	PageTabLabelStr         string
	PageTabIconObj          *icon.Icon
	PageTabShortcutObj      *shortcuts.Shortcut
	HidePageTabShortcutBool bool
	PageTabs                []IPanelPageTab
}

func NewPanelPageTab(name string) *PanelPageTab {
	return &PanelPageTab{
		PageTabVisibleBool: true,
		PageTabOrderInt:    hashNameToOrder(name),
		PageTabLabelStr:    name,
	}
}

func (t *PanelPageTab) GetPageTabLabel() string {
	return t.PageTabLabelStr
}

func (t *PanelPageTab) GetPageTabOrder() int {
	return t.PageTabOrderInt
}

func (t *PanelPageTab) GetPageTabIcon() *icon.Icon {
	return t.PageTabIconObj
}

func (t *PanelPageTab) IsPageTabVisible() bool {
	return t.PageTabVisibleBool
}

func (t *PanelPageTab) GetPageTabShortcut() *shortcuts.Shortcut {
	return t.PageTabShortcutObj
}

func (t *PanelPageTab) SetPageTabShortcut(shortcut string) {
	t.PageTabShortcutObj = shortcuts.NewShortcut(shortcut)
}

func (t *PanelPageTab) IsPageTabShortcutHidden() bool {
	return t.HidePageTabShortcutBool
}

func (t *PanelPageTab) GetPageTabs() []IPanelPageTab {
	return t.PageTabs
}

func (t *PanelPageTab) SetPageTabs(tabs []IPanelPageTab) {
	t.PageTabs = tabs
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
