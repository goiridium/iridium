package column

import (
	"maps"
	"strconv"

	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/core"
)

type ColumnInstance[T core.Model] struct {
	ColumConcrete[T]
	ColumnCellConcrete[T]
	ValueStr string
}

func (c *ColumnInstance[T]) GetCellAttributes() templ.Attributes {
	var attributes templ.Attributes
	copyCellAttributes := c.ColumnCellConcrete.CopyAttributes(c.ValueStr)
	if c.ClickToCopyBool {
		attributes = make(templ.Attributes, len(copyCellAttributes)+len(c.CellAttributesMap)+3)
	} else {
		attributes = make(templ.Attributes, len(c.CellAttributesMap)+3)
	}
	maps.Copy(attributes, copyCellAttributes)
	attributes["data-col-key"] = c.Key
	if c.MaxTextWidthPxInt > 0 {
		attributes["data-max-text-width"] = strconv.Itoa(c.MaxTextWidthPxInt)
	}
	if c.MaxSpanBool {
		attributes["data-max-span"] = true
	}
	maps.Copy(attributes, c.CellAttributesMap)
	return attributes
}
