package components

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
)

type TextColumnInstance struct {
	TextColumnConcrete
	ValueStr string
}

func NewTextColumnInstance(value string, columnDef *TextColumnConcrete) *TextColumnInstance {
	return &TextColumnInstance{
		TextColumnConcrete: *columnDef,
		ValueStr:           value,
	}
}

func (t *TextColumnInstance) Component() templ.Component {
	return bootstrap.MustResolveTypedView(views.TextColumn, t)
}
