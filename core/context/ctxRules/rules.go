package ctxRules

import "time"

type ICtxRule interface {
	Get(path string) (string, error)
	GetArr(path string) ([]string, error)
	GetRaw(path string) (string, error)
	GetRawArr(path string) ([]string, error)
	WillValidate() bool
}

// IFieldLabeler is implemented by rule contexts that can name another field
// of the form by its label, for a message that refers to it. The path is
// read as ICtxRule.Get reads it (relative inside a repeater row).
type IFieldLabeler interface {
	FieldLabel(path string) (string, bool)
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
