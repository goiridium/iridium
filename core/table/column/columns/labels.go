package columns

import (
	stdcontext "context"

	"github.com/a-h/templ"

	"github.com/goiridium/iridium/core/internal/format"
	"github.com/goiridium/iridium/core/table/column"
)

// labelledCellAttributes returns the attributes of a cell that shows its value
// by labels: a click copies the label it shows.
func labelledCellAttributes(cell column.Cell, labels format.Labels, contexts []stdcontext.Context) templ.Attributes {
	if len(contexts) > 0 {
		if label, ok := labels.Label(contexts[0], cell.ValueStr); ok {
			cell.ValueStr = label
		}
	}
	return cell.GetCellAttributes(contexts...)
}
