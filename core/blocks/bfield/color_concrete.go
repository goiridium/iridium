package bfield

import (
	"github.com/a-h/templ"
	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
)

type IColorBlock interface {
	IFieldBlock
	BlockComponent(block IColorBlock) templ.Component
}

type ColorBlock struct{}

func NewColorBlock() *ColorBlock {
	return &ColorBlock{}
}

func (cb *ColorBlock) BlockComponent(block IColorBlock) templ.Component {
	return bootstrap.MustResolveTypedView(views.ColorBlock, block)
}

// BrowserColour is the value an <input type="color"> holds for value: the
// browser keeps a colour only as #rrggbb in lower case and turns anything
// else into black. A #rrggbb or #rgb value (any case) is that colour in the
// browser's form; anything else (empty, a named colour) is fallback's, else
// black. The colour field renders it, and the form compares what the browser
// sends with it, so a stored #FF8800 isn't taken for a change to #ff8800.
func BrowserColour(value, fallback string) string {
	if colour, ok := browserHex(value); ok {
		return colour
	}
	if colour, ok := browserHex(fallback); ok {
		return colour
	}
	return "#000000"
}

func browserHex(value string) (string, bool) {
	if len(value) != 4 && len(value) != 7 || value[0] != '#' {
		return "", false
	}
	digits := make([]byte, 0, 6)
	for i := 1; i < len(value); i++ {
		c := value[i]
		switch {
		case c >= '0' && c <= '9', c >= 'a' && c <= 'f':
		case c >= 'A' && c <= 'F':
			c += 'a' - 'A'
		default:
			return "", false
		}
		digits = append(digits, c)
		if len(value) == 4 {
			digits = append(digits, c)
		}
	}
	return "#" + string(digits), true
}
