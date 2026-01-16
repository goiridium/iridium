package rules

import (
	"strings"

	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context/ctxPage"
	"github.com/iridiumgo/iridium/core/context/ctxRules"
	"github.com/iridiumgo/iridium/i18n"
)

// CustomArr allows you to use your own validation function for a multi-value field.
func CustomArr[M core.Model](validationFunc func(ctx *ctxPage.Field[M], value []string) (bool, string)) CustomRule[M] {
	return CustomRule[M]{
		DeterminesRequiredState: false,
		ValidationCallback:      validationFunc,
	}
}

// Custom allows you to use your own validation function for a single-value field.
func Custom[M core.Model](validationFunc func(ctx *ctxPage.Field[M], value string) (bool, string)) CustomRule[M] {
	return CustomRule[M]{
		DeterminesRequiredState: false,
		ValidationCallback: func(ctx *ctxPage.Field[M], value []string) (bool, string) {
			var v = ""
			if len(value) > 0 {
				v = value[0]
			}
			return validationFunc(ctx, v)
		},
	}
}

// Required checks if a field has at least one non-empty value.
func Required() Rule {
	return Rule{
		DeterminesRequiredState: true,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, string) {
			if len(value) == 0 {
				return false, i18n.T("validation.required")
			}
			for _, v := range value {
				if strings.TrimSpace(v) != "" {
					return true, ""
				}
			}
			return false, i18n.T("validation.required")
		},
	}
}

// RequiredIf requires this field when another field equals a specific value.
func RequiredIf(field, equals string) Rule {
	return Rule{
		DeterminesRequiredState: true,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, string) {
			if ov, err := ctx.GetArr(field); err == nil && len(ov) > 0 && ov[0] == equals {
				return Required().ValidationCallback(ctx, value) // TODO - check if value in here
			}
			return true, ""
		},
	}
}

// RequiredWith requires this field when any of the listed fields are present.
func RequiredWith(fields []string) Rule {
	return Rule{
		DeterminesRequiredState: true,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, string) {
			for _, f := range fields {
				if ov, err := ctx.GetArr(f); err == nil && len(ov) > 0 && strings.TrimSpace(ov[0]) != "" {
					return Required().ValidationCallback(ctx, value) // TODO - check if value in here
				}
			}
			return true, ""
		},
	}
}

// Filled passes if at least one item is non-empty.
func Filled() Rule {
	return Rule{
		DeterminesRequiredState: true,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, string) {
			for _, s := range value {
				if strings.TrimSpace(s) != "" {
					return true, ""
				}
			}
			return false, i18n.T("validation.filled")
		},
	}
}

// Prohibited fails if any non-empty value is provided.
func Prohibited() Rule {
	return Rule{
		DeterminesRequiredState: false,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, string) {
			if len(value) > 0 {
				for _, s := range value {
					if strings.TrimSpace(s) != "" {
						return false, i18n.T("validation.prohibited")
					}
				}
			}
			return true, ""
		},
	}
}

// Prohibits fails if this field is present and the other field is also present.
func Prohibits(other string) Rule {
	return Rule{
		DeterminesRequiredState: false,
		ValidationCallback: func(ctx ctxRules.ICtxRule, value []string) (bool, string) {
			thisPresent := false
			for _, s := range value {
				if strings.TrimSpace(s) != "" {
					thisPresent = true
					break
				}
			}
			if !thisPresent {
				return true, ""
			}

			if ov, err := ctx.GetArr(other); err == nil {
				for _, s := range ov {
					if strings.TrimSpace(s) != "" {
						return false, i18n.T("validation.prohibits", other)
					}
				}
			}
			return true, ""
		},
	}
}
