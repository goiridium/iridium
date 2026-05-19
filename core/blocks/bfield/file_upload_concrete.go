package bfield

import "github.com/a-h/templ"

type IFileUploadBlock interface {
	IFieldBlock
	StoragePathStr() string
	Capture() bool
	IsDraggable() bool
	IsDeleteable() bool

	BlockComponent(block IFileUploadBlock) templ.Component
}
