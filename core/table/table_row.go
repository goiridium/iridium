package table

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/action/actions"

	"github.com/goiridium/iridium/core/table/column"
	"github.com/goiridium/iridium/core/table/config"
	"github.com/goiridium/iridium/core/table/tableactions"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/viewname"
)

// TableRowInstance is a resolved table row, as its view renders it.
type TableRowInstance struct {
	ID string
	// Model is the row's model, a value of the table's model type.
	Model                     any
	Columns                   []column.IColumnCell
	Actions                   []actions.IActionConcrete
	GroupedActions            *tableactions.RowGroupedActionsConcrete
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
	RowBackgroundColor string
	// InfinitePage is the page of an infinite table's result the row is on,
	// and RowNumber the row's place in that result, counted from 1. Both are
	// 0 in a paginated table.
	InfinitePage int
	RowNumber    int
	// TableFEID is the front-end id of the table the row belongs to, so ids
	// inside the row stay unique when two tables show the same record.
	TableFEID string
}

func (tr *TableRowInstance) HasLeftGroupedActions() bool {
	return tr.GroupedActionPositionStr == config.GroupedActionsLeft && tr.GroupedActions != nil
}

func (tr *TableRowInstance) HasRightRowActions() bool {
	return len(tr.Actions) > 0 || (tr.GroupedActionPositionStr != config.GroupedActionsLeft && tr.GroupedActions != nil)
}

func (tr *TableRowInstance) ShouldRenderLeftActionColumn() bool {
	return tr.RenderLeftActionColumn || tr.HasLeftGroupedActions()
}

func (tr *TableRowInstance) ShouldRenderRightActionColumn() bool {
	return tr.RenderRightActionColumn || tr.HasRightRowActions()
}

// HasOpenableMenu reports whether the row has an actions menu, and a button that
// isn't disabled to open it with (TriggerDisabled).
func (tr *TableRowInstance) HasOpenableMenu() bool {
	return tr.GroupedActions != nil && !tr.GroupedActions.Trigger.IsDisabled()
}

func (tr *TableRowInstance) HasRightClickContextMenu() bool {
	return tr.RightClickContextMenuBool && tr.HasOpenableMenu()
}

func (tr *TableRowInstance) HasRowClickAction() bool {
	return len(tr.RowClickAttributes) > 0
}

func (tr *TableRowInstance) HasDoubleClickAction() bool {
	return len(tr.DoubleClickAttributes) > 0
}

func (tr *TableRowInstance) Component() templ.Component {
	return registry.MustResolveTypedView(viewname.TableRow, tr)
}

// RowClass returns the row's class string. A "class" entry in RowAttributes
// fully OVERRIDES the default "ir-table-row" (it is not merged): the consumer is
// responsible for re-including "ir-table-row" plus any extras if they want the
// base styling kept. Inspect the current class first to get it right. Rendering
// the class here (rather than spreading a second class attribute, which the
// browser ignores as a duplicate) is what makes the override take effect.
func (tr *TableRowInstance) RowClass() string {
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
func (tr *TableRowInstance) RowAttributesMerged() templ.Attributes {
	return tr.RowAttributesMergedWithClick(true)
}

// RowAttributesMergedWithClick builds the row attributes and optionally includes
// the single-click action attributes. Dual row actions render those attributes
// on separate hidden HTMX targets so each event can issue its own request.
func (tr *TableRowInstance) RowAttributesMergedWithClick(includeClick bool) templ.Attributes {
	bgExtra := 0
	if tr.RowBackgroundColor != "" {
		bgExtra = 1
	}
	clickAttrs := 0
	if includeClick {
		clickAttrs = len(tr.RowClickAttributes)
	}
	out := make(templ.Attributes, clickAttrs+len(tr.RowAttributes)+4+2*bgExtra)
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
	// Auto-inject background-color, and a contrasting text colour for an opaque
	// hex background, BEFORE consumer attributes so the consumer can still
	// override the style if they want. A translucent or non-hex background
	// keeps the theme's text colour, which follows light and dark mode. The
	// text colour is also passed on as --ir-row-foreground, for link buttons
	// and outline badges, whose theme colour could be the row's.
	if tr.RowBackgroundColor != "" {
		style := "background-color: " + tr.RowBackgroundColor + ";"
		if textColor, ok := tools.OpaqueContrastTextColor(tr.RowBackgroundColor); ok {
			style += " color: " + textColor + "; --ir-row-foreground: " + textColor + ";"
		}
		out["style"] = style
		out["data-row-colored"] = true
	}
	// Consumer attributes are applied last so they override everything.
	for k, v := range tr.RowAttributes {
		if k != "class" {
			out[k] = v
		}
	}
	return out
}

// ContrastTextColor returns "#000000" or "#FFFFFF", whichever reads better on
// the background colour. See tools.ContrastTextColor.
func ContrastTextColor(hex string) string {
	return tools.ContrastTextColor(hex)
}
