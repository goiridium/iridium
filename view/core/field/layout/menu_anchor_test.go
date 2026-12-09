package layout

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
)

type anchorProbeMenu struct {
	position string
	offset   int
}

func (m anchorProbeMenu) GetTitle() string                { return "" }
func (m anchorProbeMenu) GetMenuGroups() []IViewMenuGroup { return nil }
func (m anchorProbeMenu) ShouldShowGroupNames() bool      { return false }
func (m anchorProbeMenu) GetPosition() string             { return m.position }
func (m anchorProbeMenu) GetOffsetPx() int                { return m.offset }
func (m anchorProbeMenu) GetAvatar() string               { return "" }
func (m anchorProbeMenu) GetLabel() string                { return "Ada" }
func (m anchorProbeMenu) GetDescription() string          { return "" }
func (m anchorProbeMenu) ShouldHideAvatar() bool          { return false }
func (m anchorProbeMenu) Component() templ.Component      { return NewMenu(m).UserMenuComponent() }

// The popover's x-anchor attribute was written as a single dynamic name,
// "x-anchor...=$refs.button", which templ's attribute-name sanitizer replaces
// with data-templ-failed-sanitization. Without x-anchor the teleported menu
// rendered in normal flow at the end of <body> instead of floating by its button.
func TestMenuPopoverIsAnchoredToItsButton(t *testing.T) {
	for name, tc := range map[string]struct {
		menu anchorProbeMenu
		want string
	}{
		"default":           {anchorProbeMenu{}, `x-anchor.fixed="$refs.button"`},
		"offset":            {anchorProbeMenu{offset: 8}, `x-anchor.fixed.offset.8="$refs.button"`},
		"offset & position": {anchorProbeMenu{offset: 4, position: "top-start"}, `x-anchor.fixed.offset.4.position.top-start="$refs.button"`},
	} {
		var rendered bytes.Buffer
		if err := tc.menu.Component().Render(context.Background(), &rendered); err != nil {
			t.Fatalf("%s: render: %v", name, err)
		}
		html := rendered.String()
		if strings.Contains(html, templ.FailedSanitizationAttributeName) {
			t.Errorf("%s: an attribute failed sanitization: %s", name, html)
		}
		if !strings.Contains(html, tc.want) {
			t.Errorf("%s: want %s in: %s", name, tc.want, html)
		}
	}
}
