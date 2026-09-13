package form

import "github.com/iridiumgo/iridium/core/blocks/config"

// ModalSize controls the rendered width of the modal dialog.
type ModalSize = config.ModalSize

const (
	ModalSizeSmall  = config.ModalSizeSmall
	ModalSizeMedium = config.ModalSizeMedium
	ModalSizeLarge  = config.ModalSizeLarge
	// ModalSizeXLarge is roughly 2/3 viewport width
	ModalSizeXLarge = config.ModalSizeXLarge
	// ModalSizeFull lets the dialog fill the viewport with a small
	// margin. For quasi-page-style modals.
	ModalSizeFull = config.ModalSizeFull
)

type ModalHeader struct {
	Title       string
	Description string
	Size        string
}
