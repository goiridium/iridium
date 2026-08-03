package rules

import (
	"strconv"

	"github.com/iridiumgo/iridium/core/context/ctxRules"
	"github.com/iridiumgo/iridium/i18n"
)

func cmpFloatAll(cmp func(float64) bool, msg func(ctx ctxRules.ICtxRule) string) *Rule {
	return &Rule{
		CurrentlyRequired: false,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) error {
			for _, s := range value {
				if s == "" {
					continue
				}
				n, err := strconv.ParseFloat(s, 64)
				if err != nil {
					return NewValidationError(i18n.T(ctx, "validation.numeric"))
				}
				if !cmp(n) {
					return NewValidationError(msg(ctx))
				}
			}
			return nil
		},
	}
}

func fmtFloat(f float64) string {
	return strconv.FormatFloat(f, 'f', -1, 64)
}
