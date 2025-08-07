package rules

import (
	"github.com/asosick/iridium/core/context"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// ValidationCallback represents the function signature for field validation
type ValidationCallback[T any] func(ctx *context.FieldContext[T], value []string) (bool, string)

// Required checks if a field has at least one non-empty value
func Required[T any]() ValidationCallback[T] {
	return func(ctx *context.FieldContext[T], value []string) (bool, string) {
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

// Email validates if all values are valid email addresses
func Email[T any]() ValidationCallback[T] {
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	return func(ctx *context.FieldContext[T], value []string) (bool, string) {
		if len(value) == 0 {
			return true, ""
		}
		for _, v := range value {
			if v == "" {
				continue
			}
			if !emailRegex.MatchString(v) {
				return false, "Please enter valid email addresses"
			}
		}
		return true, ""
	}
}

// MinLength validates minimum string length for all values
func MinLength[T any](min int) ValidationCallback[T] {
	return func(ctx *context.FieldContext[T], value []string) (bool, string) {
		if len(value) == 0 {
			return true, ""
		}
		for _, v := range value {
			if v == "" {
				continue
			}
			if utf8.RuneCountInString(v) < min {
				return false, "All values must be at least " + strconv.Itoa(min) + " characters long"
			}
		}
		return true, ""
	}
}

// MaxLength validates maximum string length for all values
func MaxLength[T any](max int) ValidationCallback[T] {
	return func(ctx *context.FieldContext[T], value []string) (bool, string) {
		for _, v := range value {
			if utf8.RuneCountInString(v) > max {
				return false, "All values must be no more than " + strconv.Itoa(max) + " characters long"
			}
		}
		return true, ""
	}
}

// Length validates exact string length for all values
func Length[T any](exact int) ValidationCallback[T] {
	return func(ctx *context.FieldContext[T], value []string) (bool, string) {
		if len(value) == 0 {
			return true, ""
		}
		for _, v := range value {
			if v == "" {
				continue
			}
			length := utf8.RuneCountInString(v)
			if length != exact {
				return false, "All values must be exactly " + strconv.Itoa(exact) + " characters long"
			}
		}
		return true, ""
	}
}

// LengthBetween validates string length within a range for all values
func LengthBetween[T any](min, max int) ValidationCallback[T] {
	return func(ctx *context.FieldContext[T], value []string) (bool, string) {
		if len(value) == 0 {
			return true, ""
		}
		for _, v := range value {
			if v == "" {
				continue
			}
			length := utf8.RuneCountInString(v)
			if length < min || length > max {
				return false, "All values must be between " + strconv.Itoa(min) + " and " + strconv.Itoa(max) + " characters long"
			}
		}
		return true, ""
	}
}

// Numeric validates if all values contain only numbers
func Numeric[T any]() ValidationCallback[T] {
	numericRegex := regexp.MustCompile(`^[0-9]+$`)
	return func(ctx *context.FieldContext[T], value []string) (bool, string) {
		if len(value) == 0 {
			return true, ""
		}
		for _, v := range value {
			if v == "" {
				continue
			}
			if !numericRegex.MatchString(v) {
				return false, "All values must contain only numbers"
			}
		}
		return true, ""
	}
}

// Alpha validates if all values contain only letters
func Alpha[T any]() ValidationCallback[T] {
	alphaRegex := regexp.MustCompile(`^[a-zA-Z]+$`)
	return func(ctx *context.FieldContext[T], value []string) (bool, string) {
		if len(value) == 0 {
			return true, ""
		}
		for _, v := range value {
			if v == "" {
				continue
			}
			if !alphaRegex.MatchString(v) {
				return false, "All values must contain only letters"
			}
		}
		return true, ""
	}
}

// AlphaNumeric validates if all values contain only letters and numbers
func AlphaNumeric[T any]() ValidationCallback[T] {
	alphaNumRegex := regexp.MustCompile(`^[a-zA-Z0-9]+$`)
	return func(ctx *context.FieldContext[T], value []string) (bool, string) {
		if len(value) == 0 {
			return true, ""
		}
		for _, v := range value {
			if v == "" {
				continue
			}
			if !alphaNumRegex.MatchString(v) {
				return false, "All values must contain only letters and numbers"
			}
		}
		return true, ""
	}
}

// Matches validates all values against a custom regex pattern
func Matches[T any](pattern string, errorMessage string) ValidationCallback[T] {
	regex := regexp.MustCompile(pattern)
	return func(ctx *context.FieldContext[T], value []string) (bool, string) {
		if len(value) == 0 {
			return true, ""
		}
		for _, v := range value {
			if v == "" {
				continue
			}
			if !regex.MatchString(v) {
				if errorMessage == "" {
					return false, "Invalid format"
				}
				return false, errorMessage
			}
		}
		return true, ""
	}
}

// In validates if all values are in a list of allowed values
func In[T any](allowed []string) ValidationCallback[T] {
	allowedMap := make(map[string]bool)
	for _, v := range allowed {
		allowedMap[v] = true
	}

	return func(ctx *context.FieldContext[T], value []string) (bool, string) {
		for _, v := range value {
			if !allowedMap[v] {
				return false, "All values must be one of: " + strings.Join(allowed, ", ")
			}
		}
		return true, ""
	}
}

// NotIn validates if all values are not in a list of forbidden values
func NotIn[T any](forbidden []string) ValidationCallback[T] {
	forbiddenMap := make(map[string]bool)
	for _, v := range forbidden {
		forbiddenMap[v] = true
	}

	return func(ctx *context.FieldContext[T], value []string) (bool, string) {
		for _, v := range value {
			if forbiddenMap[v] {
				return false, "This value is not allowed"
			}
		}
		return true, ""
	}
}

// URL validates if all values are valid URLs
func URL[T any]() ValidationCallback[T] {
	urlRegex := regexp.MustCompile(`^https?:\/\/(www\.)?[-a-zA-Z0-9@:%._\+~#=]{1,256}\.[a-zA-Z0-9()]{1,6}\b([-a-zA-Z0-9()@:%_\+.~#?&//=]*)$`)
	return func(ctx *context.FieldContext[T], value []string) (bool, string) {
		if len(value) == 0 {
			return true, ""
		}
		for _, v := range value {
			if v == "" {
				continue
			}
			if !urlRegex.MatchString(v) {
				return false, "Please enter valid URLs"
			}
		}
		return true, ""
	}
}

// Phone validates if all values are valid phone numbers (basic validation)
func Phone[T any]() ValidationCallback[T] {
	phoneRegex := regexp.MustCompile(`^\+?[\d\s\-\(\)]+$`)
	return func(ctx *context.FieldContext[T], value []string) (bool, string) {
		if len(value) == 0 {
			return true, ""
		}
		for _, v := range value {
			if v == "" {
				continue
			}
			// Remove common separators to check length
			cleaned := strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(v, " ", ""), "-", ""), "(", ""), ")", "")
			cleaned = strings.TrimPrefix(cleaned, "+")

			if !phoneRegex.MatchString(v) {
				return false, "Please enter valid phone numbers"
			}

			if len(cleaned) < 10 || len(cleaned) > 15 {
				return false, "Phone numbers must be between 10 and 15 digits"
			}
		}
		return true, ""
	}
}

// Simplifies creating custom validation callback without injecting the context
func Custom[T any](validationFunc func(value []string) (bool, string)) ValidationCallback[T] {
	return func(ctx *context.FieldContext[T], value []string) (bool, string) {
		return validationFunc(value)
	}
}

// MinCount validates minimum number of values (useful for multiselects)
func MinCount[T any](min int) ValidationCallback[T] {
	return func(ctx *context.FieldContext[T], value []string) (bool, string) {
		count := 0
		for _, v := range value {
			if strings.TrimSpace(v) != "" {
				count++
			}
		}
		if count < min {
			return false, "Please select at least " + strconv.Itoa(min) + " option(s)"
		}
		return true, ""
	}
}

// MaxCount validates maximum number of values (useful for multiselects)
func MaxCount[T any](max int) ValidationCallback[T] {
	return func(ctx *context.FieldContext[T], value []string) (bool, string) {
		count := 0
		for _, v := range value {
			if strings.TrimSpace(v) != "" {
				count++
			}
		}
		if count > max {
			return false, "Please select no more than " + strconv.Itoa(max) + " option(s)"
		}
		return true, ""
	}
}

// CountBetween validates number of values within a range (useful for multiselects)
func CountBetween[T any](min, max int) ValidationCallback[T] {
	return func(ctx *context.FieldContext[T], value []string) (bool, string) {
		count := 0
		for _, v := range value {
			if strings.TrimSpace(v) != "" {
				count++
			}
		}
		if count < min || count > max {
			return false, "Please select between " + strconv.Itoa(min) + " and " + strconv.Itoa(max) + " option(s)"
		}
		return true, ""
	}
}
