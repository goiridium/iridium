package rules

import (
	"errors"

	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxrules"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/core/tools"
)

// Unique fails when a record other than the one the form edits has the field's
// value. An empty value passes. A field's Unique adds it, and says what it can
// and can't promise.
func Unique[M core.Model]() *CustomRule[M] {
	return &CustomRule[M]{ValueValidationCallback: func(ctx *ctxform.Field[M], value []string) error {
		return refuseTaken(ctx, ctx.TakenFn, value, func(filter driver.Filter) ([]string, error) {
			if ctx.Driver == nil {
				return nil, errors.New("the form has no driver to look for other records with")
			}
			// One of them may be the record being edited, so look for two.
			page, err := ctx.Driver.Query(ctxrules.Context(ctx), driver.Query{Filters: []driver.Filter{filter}, Limit: 2})
			if err != nil {
				return nil, err
			}
			ids := make([]string, len(page.Models))
			for i := range page.Models {
				ids[i] = core.GetID(&page.Models[i])
			}
			return ids, nil
		})
	}}
}

// fieldContext is a field's context without its model type.
type fieldContext interface {
	ctxrules.ICtxRule
	ctxbase.CustomContext
}

// refuseTaken is Unique's work that is the same for every model. taken is the
// context's TakenFn.
func refuseTaken(ctx fieldContext, taken func(string, ctxform.HoldersFunc) (bool, error), value []string, holders ctxform.HoldersFunc) error {
	if len(value) == 0 || value[0] == "" || tools.CallbackSkipped(ctx) {
		return nil
	}
	if taken == nil {
		logger.Assert("Unique ran outside a form, which tells it the record to leave out")
		return NewValidationError(Message(ctx, "validation.general"))
	}
	refused, err := taken(value[0], holders)
	if err != nil {
		_ = tools.CallbackFailed(ctx, "Unique", err)
		return nil
	}
	if refused {
		return NewValidationError(Message(ctx, "validation.unique"))
	}
	return nil
}
