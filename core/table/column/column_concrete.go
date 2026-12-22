package column

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/field/fieldutil"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/internal/words"
)

// HeaderLabelID is the id of a column's label in its table's header. A
// control in the column's cells, which shows no label of its own, is named by
// it.
func HeaderLabelID(tableFEID, key string) string {
	return fieldutil.SanitizeNameToID("table-header-" + tableFEID + "-" + key)
}

type ColumnConcrete[T core.Model] struct {
	ColumnCellResolvable[T]
	Key                 string
	RelationshipNameStr string
	LabelStr            string
	TooltipStr          string
	SortableBool        bool
	SearchableBool      bool
	ToggleableBool      bool
	HiddenByDefaultBool bool
	ResizableBool       bool
	MaxTextWidthPxInt   int
	NumericBool         bool
	ColumnAttributesMap templ.Attributes
}

// NewColumn builds a column concrete with a resolved column's defaults: not
// sortable or searchable until set.
func NewColumn[T core.Model](key string) *ColumnConcrete[T] {
	return &ColumnConcrete[T]{
		Key:      key,
		LabelStr: words.Label(key),
	}
}

func (bc *ColumnConcrete[T]) GetKey() string {
	return bc.Key
}

func (bc *ColumnConcrete[T]) GetRelationshipName() string {
	return bc.RelationshipNameStr
}

func (bc *ColumnConcrete[T]) GetLabel() string {
	return bc.LabelStr
}

func (bc *ColumnConcrete[T]) GetTooltip() string {
	return bc.TooltipStr
}

func (bc *ColumnConcrete[T]) GetAttributes() templ.Attributes {
	return bc.ColumnAttributesMap
}

func (bc *ColumnConcrete[T]) IsSearchable() bool {
	return bc.SearchableBool
}

func (bc *ColumnConcrete[T]) IsToggleable() bool {
	return bc.ToggleableBool
}

func (bc *ColumnConcrete[T]) IsHiddenByDefault() bool {
	return bc.HiddenByDefaultBool
}

func (bc *ColumnConcrete[T]) IsSortable() bool {
	return bc.SortableBool
}

func (bc *ColumnConcrete[T]) IsResizable() bool {
	return bc.ResizableBool
}

func (bc *ColumnConcrete[T]) GetMaxTextWidth() int {
	return bc.MaxTextWidthPxInt
}

// IsNumeric reports whether the column holds numbers, which are right-aligned
// with tabular figures so digits line up down the column.
func (bc *ColumnConcrete[T]) IsNumeric() bool {
	return bc.NumericBool
}

// Resolver

func (bc *ColumnConcrete[T]) Resolve(ctx *ctxdriver.TableCell[T]) *ColumnInstance[T] {
	return registry.MustResolveConcreteWithContext[*ColumnConcrete[T], *ColumnInstance[T], *ctxdriver.TableCell[T]](
		ctx, resolvers.BaseColumnResolver, bc,
	)
}
