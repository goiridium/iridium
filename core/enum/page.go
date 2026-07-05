package enum

type PageSize string

type PageVerticalPadding string

const (
	PageSize3xs  PageSize = "3xs"
	PageSize2xs  PageSize = "2xs"
	PageSizeXs   PageSize = "xs"
	PageSizeSm   PageSize = "sm"
	PageSizeMd   PageSize = "md"
	PageSizeLg   PageSize = "lg"
	PageSizeXl   PageSize = "xl"
	PageSize2Xl  PageSize = "2xl"
	PageSize3Xl  PageSize = "3xl"
	PageSize4Xl  PageSize = "4xl"
	PageSize5Xl  PageSize = "5xl"
	PageSize6Xl  PageSize = "6xl"
	PageSize7Xl  PageSize = "7xl"
	PageSize8Xl  PageSize = "8xl"
	PageSize9Xl  PageSize = "9xl"
	PageSize10Xl PageSize = "10xl"
	PageSize11Xl PageSize = "11xl"
	PageSize12Xl PageSize = "12xl"
	PageSizeFull PageSize = "full"
)

const (
	PageVerticalPaddingDefault PageVerticalPadding = "default"
	PageVerticalPaddingCompact PageVerticalPadding = "compact"
	PageVerticalPaddingNone    PageVerticalPadding = "none"
)

// String returns the Tailwind max-width class for this page size.
func (s PageSize) String() string {
	return "max-w-" + string(s)
}
