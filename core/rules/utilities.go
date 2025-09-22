package rules

import (
	"strings"

	"github.com/asosick/iridium/core/context"
)

// AnyOf passes if at least one of the provided rules passes (logical OR).
// Returns the last failure message if all rules fail.
func AnyOf[Context context.CustomContext](rules ...ValidationCallback[Context]) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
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
func Bail[Context context.CustomContext](rules ...ValidationCallback[Context]) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
		for _, r := range rules {
			ok, msg := r(ctx, v)
			if !ok {
				return false, msg
			}
		}
		return true, ""
	}
}

// Exclude is a no-op placeholder for “exclude this field from validation/processing” pipelines.
// Always passes here; exclusion is handled by higher layers.
func Exclude[Context context.CustomContext]() ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) { return true, "" }
}

// ExcludeIf “excludes” this field when another field equals a specific value (no-op pass here).
func ExcludeIf[Context context.CustomContext](field, equals string, get GetField[Context]) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
		if ov, ok := get(ctx, field); ok && len(ov) > 0 && ov[0] == equals {
			return true, ""
		}
		return true, ""
	}
}

// ExcludeUnless “excludes” this field unless another field equals a specific value (no-op pass here).
func ExcludeUnless[Context context.CustomContext](field, equals string, get GetField[Context]) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
		if ov, ok := get(ctx, field); !ok || len(ov) == 0 || ov[0] != equals {
			return true, ""
		}
		return true, ""
	}
}

// ExcludeWith “excludes” this field when any of the listed fields are present (non-empty).
func ExcludeWith[Context context.CustomContext](fields []string, get GetField[Context]) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
		for _, f := range fields {
			if ov, ok := get(ctx, f); ok && len(ov) > 0 && strings.TrimSpace(ov[0]) != "" {
				return true, ""
			}
		}
		return true, ""
	}
}

// ExcludeWithout “excludes” this field when any of the listed fields are missing (empty).
func ExcludeWithout[Context context.CustomContext](fields []string, get GetField[Context]) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
		for _, f := range fields {
			if ov, ok := get(ctx, f); !ok || len(ov) == 0 || strings.TrimSpace(ov[0]) == "" {
				return true, ""
			}
		}
		return true, ""
	}
}

// Filled passes if at least one item is non-empty (after trimming) — i.e., the field has a value.
func Filled[Context context.CustomContext]() ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
		for _, s := range v {
			if strings.TrimSpace(s) != "" {
				return true, ""
			}
		}
		return false, "Must be filled"
	}
}

// Missing passes only if the field is completely absent/empty (all items empty after trimming).
func Missing[Context context.CustomContext]() ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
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
func MissingIf[Context context.CustomContext](field, equals string, get GetField[Context]) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
		if ov, ok := get(ctx, field); ok && len(ov) > 0 && ov[0] == equals {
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
func MissingUnless[Context context.CustomContext](field, equals string, get GetField[Context]) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
		if ov, ok := get(ctx, field); !ok || len(ov) == 0 || ov[0] != equals {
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
func MissingWith[Context context.CustomContext](fields []string, get GetField[Context]) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
		present := false
		for _, f := range fields {
			if ov, ok := get(ctx, f); ok && len(ov) > 0 && strings.TrimSpace(ov[0]) != "" {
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
func MissingWithAll[Context context.CustomContext](fields []string, get GetField[Context]) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
		all := true
		for _, f := range fields {
			if ov, ok := get(ctx, f); !ok || len(ov) == 0 || strings.TrimSpace(ov[0]) == "" {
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
func Nullable[Context context.CustomContext]() ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) { return true, "" }
}

// Present requires the field key to be present (len(v) > 0), regardless of content.
func Present[Context context.CustomContext]() ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
		if len(v) == 0 {
			return false, "Field must be present"
		}
		return true, ""
	}
}

// PresentIf requires presence only if another field equals a specific value.
func PresentIf[Context context.CustomContext](field, equals string, get GetField[Context]) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
		if ov, ok := get(ctx, field); ok && len(ov) > 0 && ov[0] == equals {
			if len(v) == 0 {
				return false, "Field must be present"
			}
		}
		return true, ""
	}
}

// PresentUnless requires presence unless another field equals a specific value.
func PresentUnless[Context context.CustomContext](field, equals string, get GetField[Context]) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
		if ov, ok := get(ctx, field); !ok || len(ov) == 0 || ov[0] != equals {
			if len(v) == 0 {
				return false, "Field must be present"
			}
		}
		return true, ""
	}
}

// PresentWith requires presence when any of the listed fields are present (non-empty).
func PresentWith[Context context.CustomContext](fields []string, get GetField[Context]) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
		any := false
		for _, f := range fields {
			if ov, ok := get(ctx, f); ok && len(ov) > 0 && strings.TrimSpace(ov[0]) != "" {
				any = true
				break
			}
		}
		if any && len(v) == 0 {
			return false, "Field must be present"
		}
		return true, ""
	}
}

// PresentWithAll requires presence when all listed fields are present (non-empty).
func PresentWithAll[Context context.CustomContext](fields []string, get GetField[Context]) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
		all := true
		for _, f := range fields {
			if ov, ok := get(ctx, f); !ok || len(ov) == 0 || strings.TrimSpace(ov[0]) == "" {
				all = false
				break
			}
		}
		if all && len(v) == 0 {
			return false, "Field must be present"
		}
		return true, ""
	}
}

// Prohibited fails if any non-empty value is provided (i.e., the field must not be sent).
func Prohibited[Context context.CustomContext]() ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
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
func ProhibitedIf[Context context.CustomContext](field, equals string, get GetField[Context]) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
		if ov, ok := get(ctx, field); ok && len(ov) > 0 && ov[0] == equals {
			return Prohibited[Context]()(ctx, v)
		}
		return true, ""
	}
}

// ProhibitedIfAccepted convenience variant: prohibited when the other field is “accepted” (e.g., "1").
func ProhibitedIfAccepted[Context context.CustomContext](field string, get GetField[Context]) ValidationCallback[Context] {
	return ProhibitedIf[Context](field, "1", get)
}

// ProhibitedIfDeclined convenience variant: prohibited when the other field is “declined” (e.g., "0").
func ProhibitedIfDeclined[Context context.CustomContext](field string, get GetField[Context]) ValidationCallback[Context] {
	return ProhibitedIf[Context](field, "0", get)
}

// ProhibitedUnless applies Prohibited unless another field equals a specific value.
func ProhibitedUnless[Context context.CustomContext](field, equals string, get GetField[Context]) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
		if ov, ok := get(ctx, field); !ok || len(ov) == 0 || ov[0] != equals {
			return Prohibited[Context]()(ctx, v)
		}
		return true, ""
	}
}

// Prohibits fails if this field is present (non-empty) and the other field is also present (non-empty).
// Useful for mutually exclusive inputs.
func Prohibits[Context context.CustomContext](other string, get GetField[Context]) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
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
		if ov, ok := get(ctx, other); ok {
			for _, s := range ov {
				if strings.TrimSpace(s) != "" {
					return false, "This field prohibits " + other
				}
			}
		}
		return true, ""
	}
}

// RequiredRule delegates to Required (at least one non-empty value).
func RequiredRule[Context context.CustomContext]() ValidationCallback[Context] {
	return Required[Context]()
}

// RequiredIf requires this field when another field equals a specific value.
func RequiredIf[Context context.CustomContext](field, equals string, get GetField[Context]) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
		if ov, ok := get(ctx, field); ok && len(ov) > 0 && ov[0] == equals {
			return Required[Context]()(ctx, v)
		}
		return true, ""
	}
}

// RequiredIfAccepted convenience variant: required when other field is “accepted” (e.g., "1").
func RequiredIfAccepted[Context context.CustomContext](field string, get GetField[Context]) ValidationCallback[Context] {
	return RequiredIf[Context](field, "1", get)
}

// RequiredIfDeclined convenience variant: required when other field is “declined” (e.g., "0").
func RequiredIfDeclined[Context context.CustomContext](field string, get GetField[Context]) ValidationCallback[Context] {
	return RequiredIf[Context](field, "0", get)
}

// RequiredUnless requires this field unless another field equals a specific value.
func RequiredUnless[Context context.CustomContext](field, equals string, get GetField[Context]) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
		if ov, ok := get(ctx, field); !ok || len(ov) == 0 || ov[0] != equals {
			return Required[Context]()(ctx, v)
		}
		return true, ""
	}
}

// RequiredWith requires this field when any of the listed fields are present (non-empty).
func RequiredWith[Context context.CustomContext](fields []string, get GetField[Context]) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
		for _, f := range fields {
			if ov, ok := get(ctx, f); ok && len(ov) > 0 && strings.TrimSpace(ov[0]) != "" {
				return Required[Context]()(ctx, v)
			}
		}
		return true, ""
	}
}

// RequiredWithAll requires this field when all listed fields are present (non-empty).
func RequiredWithAll[Context context.CustomContext](fields []string, get GetField[Context]) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
		all := true
		for _, f := range fields {
			if ov, ok := get(ctx, f); !ok || len(ov) == 0 || strings.TrimSpace(ov[0]) == "" {
				all = false
				break
			}
		}
		if all {
			return Required[Context]()(ctx, v)
		}
		return true, ""
	}
}

// RequiredWithout requires this field when any of the listed fields are missing (empty).
func RequiredWithout[Context context.CustomContext](fields []string, get GetField[Context]) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
		for _, f := range fields {
			if ov, ok := get(ctx, f); !ok || len(ov) == 0 || strings.TrimSpace(ov[0]) == "" {
				return Required[Context]()(ctx, v)
			}
		}
		return true, ""
	}
}

// RequiredWithoutAll requires this field when all listed fields are missing (empty).
func RequiredWithoutAll[Context context.CustomContext](fields []string, get GetField[Context]) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
		allMissing := true
		for _, f := range fields {
			if ov, ok := get(ctx, f); ok && len(ov) > 0 && strings.TrimSpace(ov[0]) != "" {
				allMissing = false
				break
			}
		}
		if allMissing {
			return Required[Context]()(ctx, v)
		}
		return true, ""
	}
}

// RequiredArrayKeys ensures the provided keys exist among the array values (treating values as keys).
func RequiredArrayKeys[Context context.CustomContext](keys ...string) ValidationCallback[Context] {
	need := setOf(keys...)
	return func(ctx Context, v []string) (bool, string) {
		have := set[string]{}
		for _, s := range v {
			have[strings.TrimSpace(s)] = struct{}{}
		}
		for k := range need {
			if _, ok := have[k]; !ok {
				return false, "Missing required array key: " + k
			}
		}
		return true, ""
	}
}

// Sometimes runs the inner rule only when the field is present (len(v) > 0).
// If the field is absent, it passes.
func Sometimes[Context context.CustomContext](inner ValidationCallback[Context]) ValidationCallback[Context] {
	return func(ctx Context, v []string) (bool, string) {
		if len(v) == 0 {
			return true, ""
		}
		return inner(ctx, v)
	}
}
