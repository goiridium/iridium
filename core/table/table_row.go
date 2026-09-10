package table

import (
	"strconv"
	"strings"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/action/actions"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/table/action"
	"github.com/iridiumgo/iridium/core/table/column"
	"github.com/iridiumgo/iridium/core/table/config"
)

type TableRowInstance[T core.Model] struct {
	ID                        string
	Model                     T
	Columns                   []column.IColumnInstance[T]
	Actions                   []actions.IActionConcrete
	GroupedActions            *action.RowGroupedActionsConcrete
	GroupedActionPositionStr  config.GroupedActionsPosition
	RightClickContextMenuBool bool
	RenderLeftActionColumn    bool
	RenderRightActionColumn   bool
	IsSelectable              bool
	ClickToSelect             bool
	ClickURL                  string
	// RowClickAttributes are the attributes that drive a whole-row single-click
	// action (hx-post / hx-confirm / @click / data-modal-url, ...). They're also
	// the signal the row template uses to decide it has a click action.
	RowClickAttributes templ.Attributes
	// DoubleClickAttributes drive the independent whole-row double-click action.
	DoubleClickAttributes templ.Attributes
	// RowAttributes are consumer-supplied attributes for the row's <tr>
	// (from TableDefinition.RowAttributes / RowAttributesFn). A "class" entry
	// fully overrides the default row class via RowClass(); the rest is merged
	// over the row-click attributes (consumer wins on a clash) via
	// RowAttributesMerged().
	RowAttributes templ.Attributes
	// RowBackgroundColor is a CSS colour string (e.g. "#ff0000" or "red") set
	// via RowBackgroundColor / RowBackgroundColorFn. When non-empty,
	// RowAttributesMerged automatically injects background-color and a
	// contrasting text color (black or white) into the style attribute.
	RowBackgroundColor      string
	InfinitePage            int
	IsInfiniteTrigger       bool
	InfiniteTriggerURL      string
	InfiniteTriggerNextPage int
	InfiniteRowAttributes   templ.Attributes
}

func (tr *TableRowInstance[T]) HasLeftGroupedActions() bool {
	return tr.GroupedActionPositionStr == config.GroupedActionsLeft && tr.GroupedActions != nil
}

func (tr *TableRowInstance[T]) HasRightRowActions() bool {
	return len(tr.Actions) > 0 || (tr.GroupedActionPositionStr != config.GroupedActionsLeft && tr.GroupedActions != nil)
}

func (tr *TableRowInstance[T]) ShouldRenderLeftActionColumn() bool {
	return tr.RenderLeftActionColumn || tr.HasLeftGroupedActions()
}

func (tr *TableRowInstance[T]) ShouldRenderRightActionColumn() bool {
	return tr.RenderRightActionColumn || tr.HasRightRowActions()
}

func (tr *TableRowInstance[T]) HasRightClickContextMenu() bool {
	return tr.RightClickContextMenuBool && tr.GroupedActions != nil
}

func (tr *TableRowInstance[T]) HasRowClickAction() bool {
	return len(tr.RowClickAttributes) > 0
}

func (tr *TableRowInstance[T]) HasDoubleClickAction() bool {
	return len(tr.DoubleClickAttributes) > 0
}

func (tr *TableRowInstance[T]) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.TableRow, tr)
}

// RowClass returns the row's class string. A "class" entry in RowAttributes
// fully OVERRIDES the default "ir-table-row" (it is not merged): the consumer is
// responsible for re-including "ir-table-row" plus any extras if they want the
// base styling kept. Inspect the current class first to get it right. Rendering
// the class here (rather than spreading a second class attribute, which the
// browser ignores as a duplicate) is what makes the override take effect.
func (tr *TableRowInstance[T]) RowClass() string {
	if tr.RowAttributes != nil {
		if c, ok := tr.RowAttributes["class"]; ok {
			if cs, ok := c.(string); ok && cs != "" {
				return cs
			}
		}
	}
	return "ir-table-row"
}

// RowAttributesMerged returns the table's row behaviour and row-click attributes
// overlaid with the consumer's RowAttributes, so the consumer wins on any clash.
// "class" is excluded because RowClass handles it separately.
func (tr *TableRowInstance[T]) RowAttributesMerged() templ.Attributes {
	return tr.RowAttributesMergedWithClick(true)
}

// RowAttributesMergedWithClick builds the row attributes and optionally includes
// the single-click action attributes. Dual row actions render those attributes
// on separate hidden HTMX targets so each event can issue its own request.
func (tr *TableRowInstance[T]) RowAttributesMergedWithClick(includeClick bool) templ.Attributes {
	bgExtra := 0
	if tr.RowBackgroundColor != "" {
		bgExtra = 1
	}
	clickAttrs := 0
	if includeClick {
		clickAttrs = len(tr.RowClickAttributes)
	}
	out := make(templ.Attributes, clickAttrs+len(tr.RowAttributes)+4+bgExtra)
	out["tabindex"] = "-1"
	out["@pointerdown"] = "activateTableRowFromEvent"
	out[":data-keyboard-active"] = "isKeyboardActiveRow($el)"
	out[":aria-current"] = "isKeyboardActiveRow($el) ? 'true' : null"
	if tr.IsSelectable {
		out["data-row-selectable"] = true
	}
	if includeClick {
		for k, v := range tr.RowClickAttributes {
			if k != "class" {
				out[k] = v
			}
		}
	}
	// Auto-inject background-color and a contrasting text colour BEFORE consumer
	// attributes so the consumer can still override the style if they want.
	if tr.RowBackgroundColor != "" {
		textColor := ContrastTextColor(tr.RowBackgroundColor)
		out["style"] = "background-color: " + tr.RowBackgroundColor + "; color: " + textColor + ";"
	}
	// Consumer attributes are applied last so they override everything.
	for k, v := range tr.RowAttributes {
		if k != "class" {
			out[k] = v
		}
	}
	return out
}

// ContrastTextColor returns either "#000000" or "#FFFFFF" based on the perceived
// luminance of the background colour, ensuring readable text on any background.
// Supports 3- and 6-digit hex colours (with or without a leading "#").
func ContrastTextColor(hex string) string {
	h := strings.TrimPrefix(hex, "#")
	if len(h) == 3 {
		h = string([]byte{h[0], h[0], h[1], h[1], h[2], h[2]})
	}
	if len(h) != 6 {
		return "#000000"
	}
	r, err := strconv.ParseInt(h[0:2], 16, 64)
	g, err2 := strconv.ParseInt(h[2:4], 16, 64)
	b, err3 := strconv.ParseInt(h[4:6], 16, 64)
	if err != nil || err2 != nil || err3 != nil {
		return "#000000"
	}
	luminance := (0.299*float64(r) + 0.587*float64(g) + 0.114*float64(b)) / 255.0
	if luminance > 0.5 {
		return "#000000"
	}
	return "#FFFFFF"
}
