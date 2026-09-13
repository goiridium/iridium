package config

// ModalSize controls the rendered width of a modal dialog.
type ModalSize string

const (
	ModalSizeSmall  ModalSize = "sm"
	ModalSizeMedium ModalSize = "md"
	ModalSizeLarge  ModalSize = "lg"
	// ModalSizeXLarge is roughly 2/3 viewport width
	ModalSizeXLarge ModalSize = "xl"
	// ModalSizeFull lets the dialog fill the viewport with a small
	// margin. For quasi-page-style modals.
	ModalSizeFull ModalSize = "full"
)

func (m ModalSize) String() string {
	return string(m)
}
