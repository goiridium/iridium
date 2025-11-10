package enum

type PageSize string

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
	PageSizeFull PageSize = "full"
)

// String returns the Tailwind max-width class for this page size.
func (s PageSize) String() string {
	return "max-w-screen-" + string(s)
}
