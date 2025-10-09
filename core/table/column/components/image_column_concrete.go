package components

import (
	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/views"
	"github.com/iridiumgo/iridium/core/table/column"
)

type ImageColumnConcrete struct {
	column.ColumConcrete
	PathStr     string
	AltPathStr  string
	RoundedBool bool
}

func (i *ImageColumnConcrete) Component(value string) templ.Component {
	return bootstrap.MustResolveTypedView(
		views.ImageColumn, &ImageColumnInstance{
			ImageColumnConcrete: *i,
			ValueStr:            value,
		},
	)
}
