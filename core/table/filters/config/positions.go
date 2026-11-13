package config

type FilterPosition string

const (
	AboveTable FilterPosition = "above"
	Pinned     FilterPosition = "pinned"
	Modal      FilterPosition = "modal"
)

func (fp FilterPosition) String() string {
	return string(fp)
}
