package actions_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-icons/icon/icons"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	coreactions "github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/attributes/shortcuts"
	"github.com/goiridium/iridium/core/blocks"
	"github.com/goiridium/iridium/core/layout/menu"
	"github.com/goiridium/iridium/core/table/tableactions"
	"github.com/goiridium/iridium/view/core/table/actions"
)

// A row's menu opens from a button that shows only an icon, and the button had
// no name: a screen reader announced every row's as "button".
func TestRowMenuTriggerHasAName(t *testing.T) {
	viewdefaults.RegisterDefaultViews()
	for _, c := range []struct {
		name       string
		label      string
		tooltip    string
		attributes templ.Attributes
		want       string
	}{
		{name: "icon only", want: `aria-label="Row actions"`},
		{name: "a label", label: "More"},
		{name: "a tooltip", tooltip: "More for this row", want: `aria-label="More for this row"`},
		{name: "a name from the app", attributes: templ.Attributes{"aria-label": "More for Ada"}, want: `aria-label="More for Ada"`},
	} {
		t.Run(c.name, func(t *testing.T) {
			trigger := *blocks.NewButton("Actions")
			trigger.IconObj = icons.EllipsisVertical
			trigger.LabelStr = c.label
			trigger.TooltipStr = c.tooltip
			trigger.AttributesMap = c.attributes
			menu := &tableactions.RowGroupedActionsConcrete{Trigger: trigger}

			var rendered bytes.Buffer
			if err := actions.NewRowGroupedActions(menu).Component().Render(context.Background(), &rendered); err != nil {
				t.Fatalf("render: %v", err)
			}
			html := rendered.String()
			if c.want == "" {
				if strings.Contains(html, "aria-label") {
					t.Errorf("a trigger with a label has another name: %s", html)
				}
			} else if !strings.Contains(html, c.want) || strings.Count(html, "aria-label=") != 1 {
				t.Errorf("want one %s in %s", c.want, html)
			}
		})
	}
}

// Each row's trigger answers for its items' shortcuts: a shut menu's items
// aren't in the page.
func TestRowMenuTriggerAnswersForItsItemsShortcuts(t *testing.T) {
	viewdefaults.RegisterDefaultViews()
	item := blocks.NewButton("duplicate")
	item.ShortcutObj = shortcuts.NewShortcut("D")
	rowMenu := &tableactions.RowGroupedActionsConcrete{
		Trigger: *blocks.NewButton("Actions"),
		Menu: menu.MenuConcrete{MenuActions: []*coreactions.MenuActionConcrete{
			{IActionConcrete: &coreactions.ActionConcrete{ButtonObj: item}},
		}},
	}

	var rendered bytes.Buffer
	if err := actions.NewRowGroupedActions(rowMenu).Component().Render(context.Background(), &rendered); err != nil {
		t.Fatalf("render: %v", err)
	}
	for _, want := range []string{`x-shortcut="runItemShortcut"`, `data-shortcuts="[{&#34;key&#34;:&#34;D&#34;}]"`} {
		if !strings.Contains(rendered.String(), want) {
			t.Errorf("no %s in %s", want, rendered.String())
		}
	}
}
