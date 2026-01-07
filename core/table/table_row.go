package table

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core/action/actions"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/table/action"
	"github.com/iridiumgo/iridium/core/table/column"
)

type TableRowInstance[T core.Model] struct {
	ID                      string
	Model                   T
	Columns                 []column.IColumnInstance[T]
	Actions                 []actions.IActionConcrete
	GroupedActions          *action.RowGroupedActionsConcrete
	IsSelectable            bool
	ClickUrl                string // panelPath + t.Schema.GetSlug() + "/" + row.ID + "/view"
	IsInfiniteTrigger       bool
	InfiniteTriggerUrl      string
	InfiniteTriggerNextPage int
}

func (tr *TableRowInstance[T]) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.TableRow, tr)
}
