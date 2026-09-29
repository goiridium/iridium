package navigation

import (
	"testing"

	"github.com/iridiumgo/iridium-icons/icon"
	"github.com/iridiumgo/iridium/core/page/panel/IPanel"
)

// customNavElement is an application's own navigation element, with its
// children kept however the application likes.
type customNavElement struct {
	slug, label string
	children    []IPanel.IPanelNavElement
}

func (e *customNavElement) GetSlug() string                                  { return e.slug }
func (e *customNavElement) GetNavigationLabel() string                       { return e.label }
func (e *customNavElement) GetNavigationOrder() int                          { return 0 }
func (e *customNavElement) GetNavigationIcon() *icon.Icon                    { return nil }
func (e *customNavElement) GetNavigationGroup() string                       { return "" }
func (e *customNavElement) GetNavigationTooltip() string                     { return "" }
func (e *customNavElement) HasNavigationTooltip() bool                       { return false }
func (e *customNavElement) IsNavigationVisible() bool                        { return true }
func (e *customNavElement) GetNavigationChildren() []IPanel.IPanelNavElement { return e.children }

// A custom navigation element whose children lead back to one of its
// ancestors made the sidebar builder recurse until the stack overflowed: a
// fatal error that ends the process on the first page load. The element is
// left out where it would repeat, and the rest of the tree is built.
func TestNavigationCycleIsCutWhereAnElementRepeats(t *testing.T) {
	ctx := testNavCtx()
	reports := &customNavElement{slug: "/reports", label: "Reports"}
	monthly := &customNavElement{slug: "/reports/monthly", label: "Monthly"}
	archive := &customNavElement{slug: "/reports/archive", label: "Archive"}
	reports.children = []IPanel.IPanelNavElement{monthly, archive}
	monthly.children = []IPanel.IPanelNavElement{reports} // leads back to its parent
	archive.children = []IPanel.IPanelNavElement{archive} // leads back to itself

	navBar := NewNavBarWithContext("/admin", []IPanel.IPanelNavElement{reports}, ctx, nil, nil, nil, nil, NavTopMenu{}, nil)
	if len(navBar.Links) != 1 {
		t.Fatalf("top-level links = %d, want 1", len(navBar.Links))
	}
	top := navBar.Links[0]
	if len(top.SubGroups) != 2 {
		t.Fatalf("Reports has %d children, want Monthly and Archive", len(top.SubGroups))
	}
	for _, child := range top.SubGroups {
		if len(child.SubGroups) != 0 {
			t.Errorf("%s repeats an ancestor beneath it: %d children, want 0", child.Link.Name, len(child.SubGroups))
		}
	}
}
