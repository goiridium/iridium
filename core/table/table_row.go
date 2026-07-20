package table

import (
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
	ClickURL                  string
	// RowClickAttributes are the attributes that drive a whole-row click action
	// (hx-post / hx-confirm / @click / data-modal-url, ...). They're also the
	// signal the row template uses to decide it has a click action.
	RowClickAttributes templ.Attributes
	// RowAttributes are consumer-supplied attributes for the row's <tr>
	// (from TableDefinition.RowAttributes / RowAttributesFn). A "class" entry
	// fully overrides the default row class via RowClass(); the rest is merged
	// over the row-click attributes (consumer wins on a clash) via
	// RowAttributesMerged().
	RowAttributes           templ.Attributes
	InfinitePage            int
	IsInfiniteTrigger       bool
	InfiniteTriggerURL      string
	InfiniteTriggerNextPage int
	InfiniteCursor          string
	InfinitePageStartCursor string
	InfiniteHasPrevious     bool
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
	out := make(templ.Attributes, len(tr.RowClickAttributes)+len(tr.RowAttributes)+4)
	out["tabindex"] = "-1"
	out["@pointerdown"] = "activateTableRowFromEvent"
	out[":data-keyboard-active"] = "isKeyboardActiveRow($el)"
	out[":aria-current"] = "isKeyboardActiveRow($el) ? 'true' : null"
	if tr.IsSelectable {
		out["data-row-selectable"] = true
	}
	if tr.InfiniteCursor != "" {
		out["data-infinite-cursor"] = tr.InfiniteCursor
	}
	if tr.InfinitePageStartCursor != "" {
		out["data-infinite-page-start-cursor"] = tr.InfinitePageStartCursor
	}
	if tr.InfiniteHasPrevious {
		out["data-infinite-has-previous"] = true
	}
	for k, v := range tr.RowClickAttributes {
		if k != "class" {
			out[k] = v
		}
	}
	// Consumer attributes are applied last so they override the click attributes.
	for k, v := range tr.RowAttributes {
		if k != "class" {
			out[k] = v
		}
	}
	return out
}
