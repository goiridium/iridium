package bfield

import "github.com/a-h/templ"

type IFileUploadBlock interface {
	IFieldBlock
	StoragePathStr() string
	Capture() bool
	IsDraggable() bool
	IsDeletable() bool

	BlockComponent(block IFileUploadBlock) templ.Component
}
