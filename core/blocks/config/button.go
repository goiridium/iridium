package config

type ButtonStyle string

const (
	ButtonStylePrimary     ButtonStyle = ""
	ButtonStyleSecondary   ButtonStyle = "secondary"
	ButtonStyleDestructive ButtonStyle = "destructive"
	ButtonStyleOutline     ButtonStyle = "outline"
	ButtonStyleGhost       ButtonStyle = "ghost"
	ButtonStyleLink        ButtonStyle = "link"
)

func (style ButtonStyle) String() string {
	return string(style)
}

type ButtonSize string

const (
	ButtonSizeSmall  ButtonSize = "sm"
	ButtonSizeMedium ButtonSize = ""
	ButtonSizeLarge  ButtonSize = "lg"
)

func (size ButtonSize) String() string {
	return string(size)
}
