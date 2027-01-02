package navigation

import (
	"reflect"
	"slices"
	"sort"
	"strings"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/routes"

	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
)

// NavLinkGroup is a node in the sidebar navigation tree. It is recursive: each
// SubGroup is itself a NavLinkGroup, so the sidebar can render arbitrarily deep
// nesting (a page → sub-pages → sub-sub-pages …). A group with no SubGroups
// renders as a plain leaf link; a group with SubGroups renders as a collapsible
// (full mode) or a cascading flyout (mini mode).
type NavLinkGroup struct {
	Group     string
	Order     int
	Link      *NavLink
	SubGroups []*NavLinkGroup
	// BranchPrefix is the URL every page of a resource lives under: the
	// group is the current branch on any of them, its record pages (which
	// aren't in the sidebar) included. It is empty for a resource at the
	// panel's root, which every other page is under too.
	BranchPrefix string
	// routeParams names the route values the subtree's visible links are
	// filled from, including links left out because the request had none.
	routeParams []string
}

// NewNavLinkGroup builds a nav subtree. Pass a panel page context to resolve
// request-aware metadata; omitting it preserves the legacy static behavior.
func NewNavLinkGroup(prefix string, navEle pages.IPanelNavElement, contexts ...*ctxpanel.PanelPage) *NavLinkGroup {
	var ctx *ctxpanel.PanelPage
	if len(contexts) > 0 {
		ctx = contexts[0]
	}
	return newNavLinkGroup(prefix, navEle, 0, ctx)
}

// newNavLinkGroup is the recursive tree builder used by NewNavLinkGroup.
func newNavLinkGroup(prefix string, navEle pages.IPanelNavElement, depth int, ctx *ctxpanel.PanelPage) *NavLinkGroup {
	concrete := pages.ResolveNavElementConcrete(navEle, ctx)
	return newNavLinkGroupWithConcrete(prefix, navEle, depth, ctx, concrete)
}

func newNavLinkGroupWithConcrete(prefix string, navEle pages.IPanelNavElement, depth int, ctx *ctxpanel.PanelPage, concrete *pages.PanelNavElementConcrete) *NavLinkGroup {
	return buildNavLinkGroup(prefix, navEle, depth, ctx, concrete, nil)
}

// maxNavDepth is deeper than any real navigation goes. It stops an element
// whose children are new objects on every call, which no ancestor check can
// catch, from building a tree without end.
const maxNavDepth = 32

// navElementKey identifies a navigation element by its pointer, so the tree
// builder can tell when an element's children lead back to one of its
// ancestors. Elements that are not pointers have no identity to compare.
type navElementKey struct {
	elementType reflect.Type
	pointer     uintptr
}

func keyOfNavElement(element pages.IPanelNavElement) (navElementKey, bool) {
	value := reflect.ValueOf(element)
	if value.Kind() != reflect.Pointer || value.IsNil() {
		return navElementKey{}, false
	}
	return navElementKey{value.Type(), value.Pointer()}, true
}

// buildNavLinkGroup builds navEle's subtree. ancestors holds the elements
// above it: a child that is one of them (or navEle itself) would repeat the
// tree forever, so it is left out and logged.
func buildNavLinkGroup(prefix string, navEle pages.IPanelNavElement, depth int, ctx *ctxpanel.PanelPage, concrete *pages.PanelNavElementConcrete, ancestors []navElementKey) *NavLinkGroup {
	if key, ok := keyOfNavElement(navEle); ok {
		ancestors = append(slices.Clip(ancestors), key)
	}
	subGroups := make([]*NavLinkGroup, 0)
	var routeParams []string
	firstAccessibleURL := ""
	children := navEle.GetNavigationChildren()
	if depth >= maxNavDepth && len(children) > 0 {
		logger.Warn("navigation: %q is %d levels deep; its children are left out", navEle.GetSlug(), depth)
		children = nil
	}
	_, isResource := navEle.(interface{ IsPanelResource() })
	for _, sub := range children {
		if sub == nil {
			continue
		}
		if key, ok := keyOfNavElement(sub); ok && slices.Contains(ancestors, key) {
			logger.Warn("navigation: %q is its own ancestor under %q; it is left out there", sub.GetSlug(), navEle.GetSlug())
			continue
		}
		subConcrete := pages.ResolveNavElementConcrete(sub, ctx)
		if concrete.Locked && !subConcrete.Locked {
			// What is beneath a locked element is behind its access check
			// too, so it is locked with it.
			locked := *subConcrete
			locked.Locked = true
			locked.Visible = locked.Visible && locked.ShowDenied
			subConcrete = &locked
		}
		subLink := newNavLinkWithConcrete(prefix, sub, depth+1, ctx, subConcrete)
		if subConcrete.Visible {
			routeParams = append(routeParams, subLink.routeParams...)
		}
		if firstAccessibleURL == "" && subLink.Navigable && !subLink.Locked {
			firstAccessibleURL = subLink.URL
			if isResource {
				if page, ok := sub.(interface{ GetRoutePattern() string }); ok {
					firstAccessibleURL = ""
					pattern := routes.Join(navEle.GetSlug(), page.GetRoutePattern())
					routeParams = append(routeParams, routes.ParameterNames(pattern)...)
					if resolved, ok := resolveNavRoute(pattern, ctx); ok {
						firstAccessibleURL = prefix + resolved
					}
				}
			}
		}
		leaf := len(sub.GetNavigationChildren()) == 0
		// An unlabelled leaf (typically a resource's index page, which the
		// parent row already links to) would render as a blank row, and a leaf
		// with nowhere to link (a route the request cannot fill) as a dead one.
		unlabelledLeaf := leaf && strings.TrimSpace(subLink.Name) == ""
		unlinkedLeaf := leaf && !subLink.Navigable && !subLink.Locked
		if subConcrete.Visible && !unlabelledLeaf && !unlinkedLeaf {
			// Recurse through pages and navigation-only groups at any depth.
			subGroup := buildNavLinkGroup(prefix, sub, depth+1, ctx, subConcrete, ancestors)
			routeParams = append(routeParams, subGroup.routeParams...)
			// One with no link, and nothing left beneath it, is dropped here
			// as it is at the top of the sidebar.
			if subGroup.Link.Navigable || subGroup.Link.Locked || subGroup.HasSubLinks() {
				subGroups = append(subGroups, subGroup)
			}
		}
	}

	link := newNavLinkWithConcrete(prefix, navEle, depth, ctx, concrete)
	routeParams = append(routeParams, link.routeParams...)
	if isResource && len(children) > 0 {
		// Resources link to their first sub-page. Skip denied children so the
		// resource cannot point at a page whose route middleware will reject it.
		if firstAccessibleURL != "" {
			link.URL = firstAccessibleURL
			link.Navigable = true
		} else {
			link.URL = ""
			link.Navigable = false
		}
	}

	branchPrefix := ""
	// Every page of the panel is under a resource at its root.
	if isResource && strings.Trim(navEle.GetSlug(), "/") != "" {
		branchPrefix = routes.Join(prefix, navEle.GetSlug())
	}
	return &NavLinkGroup{
		Group:        concrete.Group,
		Order:        concrete.Order,
		Link:         link,
		SubGroups:    subGroups,
		BranchPrefix: branchPrefix,
		routeParams:  routeParams,
	}
}

func (nlc *NavLinkGroup) Component() templ.Component {
	return registry.MustResolveTypedView(viewname.NavLinkGroup, nlc)
}

func (ml *NavLinkGroup) HasSubLinks() bool {
	return len(ml.SubGroups) > 0
}

// SubURLs returns the URLs of every descendant link at any depth. Used to mark
// an ancestor as the "active" branch when one of its descendants is the current
// page.
func (ml *NavLinkGroup) SubURLs() []string {
	out := make([]string, 0, len(ml.SubGroups))
	for _, sub := range ml.SubGroups {
		if sub.Link.Navigable {
			out = append(out, sub.Link.URL)
		}
		out = append(out, sub.SubURLs()...)
	}
	return out
}

// Sort orders this group's direct children by Order and recurses so the whole
// subtree is ordered.
func (ml *NavLinkGroup) Sort() {
	sort.SliceStable(ml.SubGroups, func(a, b int) bool {
		return navLinkGroupLess(ml.SubGroups[a], ml.SubGroups[b])
	})
	for _, sub := range ml.SubGroups {
		sub.Sort()
	}

	if ml.Link.NavigateToFirstChild {
		if destination := ml.firstNavigableURL(); destination != "" {
			ml.Link.URL = destination
			ml.Link.Navigable = true
		}
	}
}

// navLinkGroupLess orders nav entries by Order. Every sort that uses it is
// stable, so entries of the same order (by default, every entry without one:
// pages.DefaultOrder) keep the order they were registered in.
func navLinkGroupLess(a, b *NavLinkGroup) bool {
	return a.Order < b.Order
}

func (ml *NavLinkGroup) firstNavigableURL() string {
	for _, sub := range ml.SubGroups {
		if sub.Link.Navigable && !sub.Link.Locked {
			return sub.Link.URL
		}
		if destination := sub.firstNavigableURL(); destination != "" {
			return destination
		}
	}
	return ""
}
