package column

import (
	stdcontext "context"
	"maps"
	"strconv"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core"
)

type ColumnInstance[T core.Model] struct {
	ColumnConcrete[T]
	ColumnCellConcrete[T]
	ValueStr string
	// ValuesArr are the items of a list of several, whose text ValueStr is.
	ValuesArr []string
}

// Cell returns the cell's data for its view.
func (c *ColumnInstance[T]) Cell() Cell {
	return Cell{
		Key:                   c.Key,
		ValueStr:              c.ValueStr,
		ValuesArr:             c.ValuesArr,
		NumericBool:           c.NumericBool,
		MaxTextWidthPxInt:     c.MaxTextWidthPxInt,
		ClickToCopyBool:       c.ClickToCopyBool,
		CellTooltipStr:        c.CellTooltipStr,
		CellAttributesMap:     c.CellAttributesMap,
		ComponentAttributeMap: c.ComponentAttributeMap,
	}
}

func (c *ColumnInstance[T]) GetCellAttributes(contexts ...stdcontext.Context) templ.Attributes {
	cell := c.Cell()
	return cell.GetCellAttributes(contexts...)
}

// Cell is a resolved cell as a column's view renders it. It is the same for
// every model, so the column views are compiled and registered once.
type Cell struct {
	Key      string
	ValueStr string
	// ValuesArr are the items of a list of several, whose text ValueStr is.
	ValuesArr             []string
	NumericBool           bool
	MaxTextWidthPxInt     int
	ClickToCopyBool       bool
	CellTooltipStr        string
	CellAttributesMap     templ.Attributes
	ComponentAttributeMap templ.Attributes
}

func (c *Cell) GetCellAttributes(contexts ...stdcontext.Context) templ.Attributes {
	var attributes templ.Attributes
	copyCellAttributes := copyAttributes(c.ClickToCopyBool, c.ValueStr, contexts...)
	if c.ClickToCopyBool {
		attributes = make(templ.Attributes, len(copyCellAttributes)+len(c.CellAttributesMap)+4)
	} else {
		attributes = make(templ.Attributes, len(c.CellAttributesMap)+4)
	}
	maps.Copy(attributes, copyCellAttributes)
	attributes["data-col-key"] = c.Key
	if c.NumericBool {
		attributes["data-numeric"] = true
	}
	if c.MaxTextWidthPxInt > 0 {
		attributes["data-max-text-width"] = strconv.Itoa(c.MaxTextWidthPxInt)
	}
	maps.Copy(attributes, c.CellAttributesMap)
	return attributes
}
