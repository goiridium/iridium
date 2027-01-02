package ctxform

import (
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/internal/routeparam"
	"github.com/goiridium/iridium/network/routes"
)

// SelectSearch is the context of a select's SearchResultsUsing callback.
type SelectSearch struct {
	ctxbase.Context
	// Search is what was typed in the select's search box, without the
	// spaces around it.
	Search string
}

// Param returns a route value. In a form opened from a table's row, "id" is the
// row's record ID, as in the form's other callbacks (FormSubmit).
func (s *SelectSearch) Param(name string) string {
	return s.Context.Param(rowNamed(&s.Context, name))
}

// IntParam validates a bounded integer route value.
func (s *SelectSearch) IntParam(name string, minValue, maxValue int) (int, error) {
	return routeparam.IntValue(name, s.Param(name), minValue, maxValue)
}

// rowNamed returns the route value a form's callback gets for name: "id" is the
// row's in a form opened from a table's row, also on a page with an {id} of its
// own.
func rowNamed(ctx *ctxbase.Context, name string) string {
	if name == "id" && ctx.Param(routes.TableRowParam) != "" {
		return routes.TableRowParam
	}
	return name
}
