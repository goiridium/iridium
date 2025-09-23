package rules

import (
	"strings"

	"github.com/asosick/iridium/core/context"
)

// AnyOf passes if at least one of the provided rules passes (logical OR).
// Returns the last failure message if all rules fail.
func AnyOf[M any](rules ...ValidationCallback[M]) ValidationCallback[M] {
	return func(ctx *context.FieldContext[M], v []string) (bool, string) {
		var last string
		for _, r := range rules {
			ok, msg := r(ctx, v)
			if ok {
				return true, ""
			}
			last = msg
		}
		return false, last
	}
}

// Bail runs rules in order and fails fast on the first failing rule (logical AND with short-circuit).
func Bail[M any](rules ...ValidationCallback[M]) ValidationCallback[M] {
	return func(ctx *context.FieldContext[M], v []string) (bool, string) {
		for _, r := range rules {
			ok, msg := r(ctx, v)
			if !ok {
				return false, msg
			}
		}
		return true, ""
	}
}

// Filled passes if at least one item is non-empty (after trimming) — i.e., the field has a value.
func Filled[M any]() ValidationCallback[M] {
	return func(ctx *context.FieldContext[M], v []string) (bool, string) {
		for _, s := range v {
			if strings.TrimSpace(s) != "" {
				return true, ""
			}
		}
		return false, "Must be filled"
	}
}

// Missing passes only if the field is completely absent/empty (all items empty after trimming).
func Missing[M any]() ValidationCallback[M] {
	return func(ctx *context.FieldContext[M], v []string) (bool, string) {
		if len(v) == 0 {
			return true, ""
		}
		for _, s := range v {
			if strings.TrimSpace(s) != "" {
				return false, "Must be missing"
			}
		}
		return true, ""
	}
}

// MissingIf requires the field to be missing when another field equals a specific value.
func MissingIf[M any](field, equals string) ValidationCallback[M] {
	return func(ctx *context.FieldContext[M], v []string) (bool, string) {
		if ov, err := ctx.GetArr(field); err == nil && len(ov) > 0 && ov[0] == equals {
			if len(v) == 0 {
				return true, ""
			}
			for _, s := range v {
				if strings.TrimSpace(s) != "" {
					return false, "Must be missing"
				}
			}
		}
		return true, ""
	}
}

// MissingUnless requires the field to be missing unless another field equals a specific value.
func MissingUnless[M any](field, equals string) ValidationCallback[M] {
	return func(ctx *context.FieldContext[M], v []string) (bool, string) {
		if ov, err := ctx.GetArr(field); err != nil || len(ov) == 0 || ov[0] != equals {
			if len(v) == 0 {
				return true, ""
			}
			for _, s := range v {
				if strings.TrimSpace(s) != "" {
					return false, "Must be missing"
				}
			}
		}
		return true, ""
	}
}

// MissingWith requires the field to be missing when any of the listed fields are present (non-empty).
func MissingWith[M any](fields []string) ValidationCallback[M] {
	return func(ctx *context.FieldContext[M], v []string) (bool, string) {
		present := false
		for _, f := range fields {
			if ov, err := ctx.GetArr(f); err == nil && len(ov) > 0 && strings.TrimSpace(ov[0]) != "" {
				present = true
				break
			}
		}
		if present {
			if len(v) == 0 {
				return true, ""
			}
			for _, s := range v {
				if strings.TrimSpace(s) != "" {
					return false, "Must be missing"
				}
			}
		}
		return true, ""
	}
}

// MissingWithAll requires the field to be missing when all the listed fields are present (non-empty).
func MissingWithAll[M any](fields []string) ValidationCallback[M] {
	return func(ctx *context.FieldContext[M], v []string) (bool, string) {
		all := true
		for _, f := range fields {
			if ov, err := ctx.GetArr(f); err != nil || len(ov) == 0 || strings.TrimSpace(ov[0]) == "" {
				all = false
				break
			}
		}
		if all {
			if len(v) == 0 {
				return true, ""
			}
			for _, s := range v {
				if strings.TrimSpace(s) != "" {
					return false, "Must be missing"
				}
			}
		}
		return true, ""
	}
}

// Nullable is a no-op presence rule: allows null/empty; defers other validation to subsequent rules.
func Nullable[M any]() ValidationCallback[M] {
	return func(ctx *context.FieldContext[M], v []string) (bool, string) { return true, "" }
}

// Prohibited fails if any non-empty value is provided (i.e., the field must not be sent).
func Prohibited[M any]() ValidationCallback[M] {
	return func(ctx *context.FieldContext[M], v []string) (bool, string) {
		if len(v) > 0 {
			for _, s := range v {
				if strings.TrimSpace(s) != "" {
					return false, "This field is prohibited"
				}
			}
		}
		return true, ""
	}
}

// ProhibitedIf applies Prohibited when another field equals a specific value.
func ProhibitedIf[M any](field, equals string) ValidationCallback[M] {
	return func(ctx *context.FieldContext[M], v []string) (bool, string) {
		if ov, err := ctx.GetArr(field); err == nil && len(ov) > 0 && ov[0] == equals {
			return Prohibited[M]()(ctx, v)
		}
		return true, ""
	}
}

// ProhibitedIfAccepted convenience variant: prohibited when the other field is “accepted” (e.g., "1").
func ProhibitedIfAccepted[M any](field string) ValidationCallback[M] {
	return ProhibitedIf[M](field, "1")
}

// ProhibitedIfDeclined convenience variant: prohibited when the other field is “declined” (e.g., "0").
func ProhibitedIfDeclined[M any](field string) ValidationCallback[M] {
	return ProhibitedIf[M](field, "0")
}

// ProhibitedUnless applies Prohibited unless another field equals a specific value.
func ProhibitedUnless[M any](field, equals string) ValidationCallback[M] {
	return func(ctx *context.FieldContext[M], v []string) (bool, string) {
		if ov, err := ctx.GetArr(field); err != nil || len(ov) == 0 || ov[0] != equals {
			return Prohibited[M]()(ctx, v)
		}
		return true, ""
	}
}

// Prohibits fails if this field is present (non-empty) and the other field is also present (non-empty).
// Useful for mutually exclusive inputs.
func Prohibits[M any](other string) ValidationCallback[M] {
	return func(ctx *context.FieldContext[M], v []string) (bool, string) {
		// thisPresent: any non-empty value in current field
		thisPresent := false
		for _, s := range v {
			if strings.TrimSpace(s) != "" {
				thisPresent = true
				break
			}
		}
		if !thisPresent {
			return true, ""
		}

		// otherPresent: any non-empty in other field
		if ov, err := ctx.GetArr(other); err == nil {
			for _, s := range ov {
				if strings.TrimSpace(s) != "" {
					return false, "This field prohibits " + other
				}
			}
		}
		return true, ""
	}
}

// Required checks if a field has at least one non-empty value
func Required[M any]() ValidationCallback[M] {
	return func(ctx *context.FieldContext[M], value []string) (bool, string) {
		if len(value) == 0 {
			return false, "This field is required"
		}
		for _, v := range value {
			if strings.TrimSpace(v) != "" {
				return true, ""
			}
		}
		return false, "This field is required"
	}
}

// RequiredIf requires this field when another field equals a specific value.
func RequiredIf[M any](field, equals string) ValidationCallback[M] {
	return func(ctx *context.FieldContext[M], v []string) (bool, string) {
		if ov, err := ctx.GetArr(field); err == nil && len(ov) > 0 && ov[0] == equals {
			return Required[M]()(ctx, v)
		}
		return true, ""
	}
}

// RequiredUnless requires this field unless another field equals a specific value.
func RequiredUnless[M any](field, equals string) ValidationCallback[M] {
	return func(ctx *context.FieldContext[M], v []string) (bool, string) {
		if ov, err := ctx.GetArr(field); err != nil || len(ov) == 0 || ov[0] != equals {
			return Required[M]()(ctx, v)
		}
		return true, ""
	}
}

// RequiredWith requires this field when any of the listed fields are present (non-empty).
func RequiredWith[M any](fields []string) ValidationCallback[M] {
	return func(ctx *context.FieldContext[M], v []string) (bool, string) {
		for _, f := range fields {
			if ov, err := ctx.GetArr(f); err == nil && len(ov) > 0 && strings.TrimSpace(ov[0]) != "" {
				return Required[M]()(ctx, v)
			}
		}
		return true, ""
	}
}

// RequiredWithAll requires this field when all listed fields are present (non-empty).
func RequiredWithAll[M any](fields []string) ValidationCallback[M] {
	return func(ctx *context.FieldContext[M], v []string) (bool, string) {
		all := true
		for _, f := range fields {
			if ov, err := ctx.GetArr(f); err != nil || len(ov) == 0 || strings.TrimSpace(ov[0]) == "" {
				all = false
				break
			}
		}
		if all {
			return Required[M]()(ctx, v)
		}
		return true, ""
	}
}

// RequiredWithout requires this field when any of the listed fields are missing (empty).
func RequiredWithout[M any](fields []string) ValidationCallback[M] {
	return func(ctx *context.FieldContext[M], v []string) (bool, string) {
		for _, f := range fields {
			if ov, err := ctx.GetArr(f); err != nil || len(ov) == 0 || strings.TrimSpace(ov[0]) == "" {
				return Required[M]()(ctx, v)
			}
		}
		return true, ""
	}
}

// RequiredWithoutAll requires this field when all listed fields are missing (empty).
func RequiredWithoutAll[M any](fields []string) ValidationCallback[M] {
	return func(ctx *context.FieldContext[M], v []string) (bool, string) {
		allMissing := true
		for _, f := range fields {
			if ov, err := ctx.GetArr(f); err == nil && len(ov) > 0 && strings.TrimSpace(ov[0]) != "" {
				allMissing = false
				break
			}
		}
		if allMissing {
			return Required[M]()(ctx, v)
		}
		return true, ""
	}
}

// Sometimes runs the inner rule only when the field is present (len(v) > 0).
// If the field is absent, it passes.
func Sometimes[M any](inner ValidationCallback[M]) ValidationCallback[M] {
	return func(ctx *context.FieldContext[M], v []string) (bool, string) {
		if len(v) == 0 {
			return true, ""
		}
		return inner(ctx, v)
	}
}
