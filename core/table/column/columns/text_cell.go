package columns

import (
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/internal/format"
	"github.com/goiridium/iridium/internal/registry"
)

type TextColumnCellResolvable[T core.Model] struct {
	// format is how the column shows its values (Date, Money, Limit, ...).
	format TextFormat
}

func (tccr *TextColumnCellResolvable[T]) Resolve(ctx *ctxdriver.TableCell[T]) *TextColumnCellConcrete {
	return registry.MustResolveConcreteWithContext[*TextColumnCellResolvable[T], *TextColumnCellConcrete, *ctxdriver.TableCell[T]](
		ctx, resolvers.TextColumnResolver, tccr,
	)
}

type TextColumnCellConcrete struct {
	// Format is how the cell shows its value.
	Format TextFormat
}

// TextFormat is how a text column shows its values, as a display text field
// shows its own: a label, a date or an amount of money in place of the stored
// text, text before and after it, a length to cut it to, and text for an empty
// value.
type TextFormat struct {
	format.Labels
	CurrencyStr    string
	DateLayout     string
	DateOnlyBool   bool
	LimitInt       int
	PrefixStr      string
	SuffixStr      string
	PlaceholderStr string
}
