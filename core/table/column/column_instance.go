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
	attributes := make(templ.Attributes, len(c.ColumnAttributesMap)+len(c.CellAttributesMap)+3)
	maps.Copy(attributes, c.ColumnAttributesMap)
	maps.Copy(attributes, c.CellAttributesMap)
	attributes["data-col-key"] = c.Key
	if c.MaxTextWidthPxInt > 0 {
		attributes["data-max-text-width"] = strconv.Itoa(c.MaxTextWidthPxInt)
	}
	if c.MaxSpanBool {
		attributes["data-max-span"] = true
	}
	return attributes
}
