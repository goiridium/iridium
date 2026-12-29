package fields

import (
	"context"
	"encoding/json"

	"github.com/goiridium/iridium/core/blocks/bfield"
	"github.com/goiridium/iridium/core/context/ctxrules"
	"github.com/goiridium/iridium/core/rules"
)

// typedDateMessages returns, as JSON, what a picker's script says of text typed
// into the box that isn't a date the field takes, with %s where a date goes as
// the box shows it. The server refuses such text too, but only the script can
// write a date in the box's format, so its message stands in for the server's.
// It is "" for a box that takes no typing.
func typedDateMessages(ctx context.Context, picker bfield.ITimeBlock, settings map[string]any) string {
	if settings["allowInput"] != true {
		return ""
	}
	like := "validation.date_like"
	switch {
	case settings["mode"] != "single":
		like = "validation.dates_like"
	case settings["noCalendar"] == true:
		like = "validation.time_like"
	}
	var words any = ctx
	if own, ok := picker.(ctxrules.IValidationMessages); ok {
		words = struct {
			context.Context
			ctxrules.IValidationMessages
		}{ctx, own}
		// The server's message about such text, when the app has worded it.
		if _, worded := own.ValidationMessage("validation.datetime"); worded {
			like = "validation.datetime"
		}
	}
	messages, _ := json.Marshal(map[string]string{
		"like":        rules.Message(words, like, "%s"),
		"min":         rules.Message(words, "validation.after_or_equal", "%s"),
		"max":         rules.Message(words, "validation.before_or_equal", "%s"),
		"unavailable": rules.Message(words, "validation.date_unavailable"),
	})
	return string(messages)
}
