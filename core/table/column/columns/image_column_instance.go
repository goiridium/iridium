package columns

import (
	"github.com/a-h/templ"

	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/table/column"
	"github.com/goiridium/iridium/internal/viewname"
)

type ImageColumnInstance[T core.Model] struct {
	column.ColumnInstance[T]
	ImageColumnCellConcrete
}

func (i *ImageColumnInstance[T]) GetImagePath() string {
	return imagePath(i.PathStr, i.ValueStr)
}

func (i *ImageColumnInstance[T]) Component() templ.Component {
	return instanceView(viewname.ImageColumn, i, (*ImageColumnInstance[T]).cell)
}

// cell returns the column's cell, as an image column's view renders it.
func (i *ImageColumnInstance[T]) cell() *ImageCell {
	return &ImageCell{Cell: i.Cell(), ImageColumnCellConcrete: i.ImageColumnCellConcrete}
}

// ImageCell is an image column's resolved cell, as its view renders it.
type ImageCell struct {
	column.Cell
	ImageColumnCellConcrete
}

func (i *ImageCell) GetImagePath() string {
	return imagePath(i.PathStr, i.ValueStr)
}

// imagePath is the image's path: the column's, or else the cell's value.
func imagePath(path, value string) string {
	if path == "" {
		return value
	}
	return path
}
