package ctxrules

import (
	"context"
	"net/http"
	"time"
)

// ICtxRule is what a validation rule is given: the form's other values, and
// the request the rule runs for.
type ICtxRule interface {
	Get(path string) (string, error)
	GetArr(path string) ([]string, error)
	GetRaw(path string) (string, error)
	GetRawArr(path string) ([]string, error)
	WillValidate() bool
	// GetRequest is the request the rule runs for: a rule that queries the
	// database, or needs the signed-in user or the request's language, reads
	// them through it. See Context.
	GetRequest() *http.Request
}

// Context returns the context of the request ctx's rule runs for, so a rule
// can pass it to a query: the database it finds there, the request's
// cancellation and its trace. Outside a request (a rule called directly, as
// in a test) it is context.Background().
func Context(ctx ICtxRule) context.Context {
	if ctx != nil {
		if r := ctx.GetRequest(); r != nil {
			return r.Context()
		}
	}
	return context.Background()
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
