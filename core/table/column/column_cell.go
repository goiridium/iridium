package column

import (
	stdcontext "context"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/context/ctxdriver"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/internal/registry"
)

type ColumnCellResolvable[T core.Model] struct {
	StateCallbackFn func(val string, ctx *ctxdriver.TableCell[T]) string
	ClickToCopyBool bool
	CellTooltipStr  tools.Resolvable[*ctxdriver.TableCell[T], string]
	// CellAttributesMap is a map of attributes that are applied to the cell's <td> tag
	CellAttributesMap tools.Resolvable[*ctxdriver.TableCell[T], templ.Attributes]
	// ComponentAttributeMap is a map of attributes that are applied to the component itself. This is similar to
	// how form's have their Attributes. For example, providing a style attribute here will apply it directly
	// to a badge's span tag (if column is a BadgeColumn). This is a more targeted set of attributes, than CellAttributesMap
	ComponentAttributeMap tools.Resolvable[*ctxdriver.TableCell[T], templ.Attributes]
}

func (ccr *ColumnCellResolvable[T]) Resolve(ctx *ctxdriver.TableCell[T]) *ColumnCellConcrete[T] {
	return registry.MustResolveConcreteWithContext[*ColumnCellResolvable[T], *ColumnCellConcrete[T], *ctxdriver.TableCell[T]](
		ctx, resolvers.TableCellResolver, ccr,
	)
}

func (ccr *ColumnCellResolvable[T]) GetStateCallback() func(val string, ctx *ctxdriver.TableCell[T]) string {
	return ccr.StateCallbackFn
}

type ColumnCellConcrete[T core.Model] struct {
	StateFn               func(val string, ctx *ctxdriver.TableCell[T]) string
	ClickToCopyBool       bool
	CellTooltipStr        string
	CellAttributesMap     templ.Attributes
	ComponentAttributeMap templ.Attributes
}

func (c *ColumnCellConcrete[T]) CopyAttributes(value string, contexts ...stdcontext.Context) templ.Attributes {
	return copyAttributes(c.ClickToCopyBool, value, contexts...)
}

// copyAttributes are the attributes of a cell that copies value when clicked,
// or none.
func copyAttributes(clickToCopy bool, value string, contexts ...stdcontext.Context) templ.Attributes {
	if !clickToCopy {
		return nil
	}
	return templ.Attributes{
		"data-click-to-copy":          true,
		"data-copy-value":             value,
		"role":                        "button",
		"tabindex":                    "0",
		"aria-label":                  i18n.T(contextFor(contexts), "ui.clipboard.copy_value"),
		"@click.capture.stop.prevent": "copyColumnValue",
		"@keydown.enter.prevent":      "copyColumnValue",
		"@keydown.space.prevent":      "copyColumnValue",
	}
}

func contextFor(contexts []stdcontext.Context) stdcontext.Context {
	if len(contexts) == 0 {
		return nil
	}
	return contexts[0]
}
