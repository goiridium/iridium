package config

type FlatpickrMode string

const (
	// ModeSingle selects a single date.
	ModeSingle FlatpickrMode = "single"
	// ModeDateTime selects a single date with time.
	ModeDateTime FlatpickrMode = "datetime"
	// ModeMultiple selects multiple dates.
	ModeMultiple FlatpickrMode = "multiple"
	// ModeRange selects a date range.
	ModeRange FlatpickrMode = "range"
)

func (fm FlatpickrMode) String() string {
	return string(fm)
}
