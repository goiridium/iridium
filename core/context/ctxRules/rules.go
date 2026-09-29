package ctxRules

import "time"

type ICtxRule interface {
	Get(path string) (string, error)
	GetArr(path string) ([]string, error)
	GetRaw(path string) (string, error)
	GetRawArr(path string) ([]string, error)
	WillValidate() bool
}

// IDateTimeStateParser is implemented by field contexts that can interpret a
// timezone-free browser value using the field's configured location.
type IDateTimeStateParser interface {
	ParseDateTimeState(value string) (time.Time, error)
}

// IDateTimeStateFormatter is implemented by field contexts that can write a
// time the way the field holds it: as wall-clock time in its location.
type IDateTimeStateFormatter interface {
	FormatDateTimeState(value time.Time) (string, error)
}
