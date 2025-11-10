package enum

type PageSize string

const (
	PageSize3xs  = "3xs"
	PageSize2xs  = "2xs"
	PageSizeXs   = "xs"
	PageSizeSm   = "sm"
	PageSizeMd   = "md"
	PageSizeLg   = "lg"
	PageSizeXl   = "xl"
	PageSize2Xl  = "2xl"
	PageSize3Xl  = "3xl"
	PageSize4Xl  = "4xl"
	PageSize5Xl  = "5xl"
	PageSize6Xl  = "6xl"
	PageSize7Xl  = "7xl"
	PageSizeFull = "full"
)

func (s PageSize) String() string {
	return "max-w-screen-" + string(s)
}
