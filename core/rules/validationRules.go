package rules

import (
	"iridium/core/context"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"
)

// ValidationCallback represents the function signature for field validation
type ValidationCallback[T any] func(ctx *context.FieldContext[T], value string) (bool, string)

// Required checks if a field has a non-empty value
func Required[T any]() ValidationCallback[T] {
	return func(ctx *context.FieldContext[T], value string) (bool, string) {
		if strings.TrimSpace(value) == "" {
			return false, "This field is required"
		}
		return true, ""
	}
}

// Email validates if the value is a valid email address
func Email[T any]() ValidationCallback[T] {
	emailRegex := regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)
	return func(ctx *context.FieldContext[T], value string) (bool, string) {
		if value == "" {
			return true, ""
		}
		if !emailRegex.MatchString(value) {
			return false, "Please enter a valid email address"
		}
		return true, ""
	}
}

// MinLength validates minimum string length
func MinLength[T any](min int) ValidationCallback[T] {
	return func(ctx *context.FieldContext[T], value string) (bool, string) {
		if value == "" {
			return true, ""
		}
		if utf8.RuneCountInString(value) < min {
			return false, "Must be at least " + strconv.Itoa(min) + " characters long"
		}
		return true, ""
	}
}

// MaxLength validates maximum string length
func MaxLength[T any](max int) ValidationCallback[T] {
	return func(ctx *context.FieldContext[T], value string) (bool, string) {
		if utf8.RuneCountInString(value) > max {
			return false, "Must be no more than " + strconv.Itoa(max) + " characters long"
		}
		return true, ""
	}
}

// Length validates exact string length
func Length[T any](exact int) ValidationCallback[T] {
	return func(ctx *context.FieldContext[T], value string) (bool, string) {
		if value == "" {
			return true, ""
		}
		length := utf8.RuneCountInString(value)
		if length != exact {
			return false, "Must be exactly " + strconv.Itoa(exact) + " characters long"
		}
		return true, ""
	}
}

// LengthBetween validates string length within a range
func LengthBetween[T any](min, max int) ValidationCallback[T] {
	return func(ctx *context.FieldContext[T], value string) (bool, string) {
		if value == "" {
			return true, ""
		}
		length := utf8.RuneCountInString(value)
		if length < min || length > max {
			return false, "Must be between " + strconv.Itoa(min) + " and " + strconv.Itoa(max) + " characters long"
		}
		return true, ""
	}
}

// Numeric validates if the value contains only numbers
func Numeric[T any]() ValidationCallback[T] {
	numericRegex := regexp.MustCompile(`^[0-9]+$`)
	return func(ctx *context.FieldContext[T], value string) (bool, string) {
		if value == "" {
			return true, ""
		}
		if !numericRegex.MatchString(value) {
			return false, "Must contain only numbers"
		}
		return true, ""
	}
}

// Alpha validates if the value contains only letters
func Alpha[T any]() ValidationCallback[T] {
	alphaRegex := regexp.MustCompile(`^[a-zA-Z]+$`)
	return func(ctx *context.FieldContext[T], value string) (bool, string) {
		if value == "" {
			return true, ""
		}
		if !alphaRegex.MatchString(value) {
			return false, "Must contain only letters"
		}
		return true, ""
	}
}

// AlphaNumeric validates if the value contains only letters and numbers
func AlphaNumeric[T any]() ValidationCallback[T] {
	alphaNumRegex := regexp.MustCompile(`^[a-zA-Z0-9]+$`)
	return func(ctx *context.FieldContext[T], value string) (bool, string) {
		if value == "" {
			return true, ""
		}
		if !alphaNumRegex.MatchString(value) {
			return false, "Must contain only letters and numbers"
		}
		return true, ""
	}
}

// Matches validates against a custom regex pattern
func Matches[T any](pattern string, errorMessage string) ValidationCallback[T] {
	regex := regexp.MustCompile(pattern)
	return func(ctx *context.FieldContext[T], value string) (bool, string) {
		if value == "" {
			return true, ""
		}
		if !regex.MatchString(value) {
			if errorMessage == "" {
				return false, "Invalid format"
			}
			return false, errorMessage
		}
		return true, ""
	}
}

// In validates if the value is in a list of allowed values
func In[T any](allowed []string) ValidationCallback[T] {
	allowedMap := make(map[string]bool)
	for _, v := range allowed {
		allowedMap[v] = true
	}

	return func(ctx *context.FieldContext[T], value string) (bool, string) {
		if value == "" {
			return true, ""
		}
		if !allowedMap[value] {
			return false, "Must be one of: " + strings.Join(allowed, ", ")
		}
		return true, ""
	}
}

// NotIn validates if the value is not in a list of forbidden values
func NotIn[T any](forbidden []string) ValidationCallback[T] {
	forbiddenMap := make(map[string]bool)
	for _, v := range forbidden {
		forbiddenMap[v] = true
	}

	return func(ctx *context.FieldContext[T], value string) (bool, string) {
		if forbiddenMap[value] {
			return false, "This value is not allowed"
		}
		return true, ""
	}
}

// URL validates if the value is a valid URL
func URL[T any]() ValidationCallback[T] {
	urlRegex := regexp.MustCompile(`^https?:\/\/(www\.)?[-a-zA-Z0-9@:%._\+~#=]{1,256}\.[a-zA-Z0-9()]{1,6}\b([-a-zA-Z0-9()@:%_\+.~#?&//=]*)$`)
	return func(ctx *context.FieldContext[T], value string) (bool, string) {
		if value == "" {
			return true, ""
		}
		if !urlRegex.MatchString(value) {
			return false, "Please enter a valid URL"
		}
		return true, ""
	}
}

// Phone validates if the value is a valid phone number (basic validation)
func Phone[T any]() ValidationCallback[T] {
	phoneRegex := regexp.MustCompile(`^\+?[\d\s\-\(\)]+$`)
	return func(ctx *context.FieldContext[T], value string) (bool, string) {
		if value == "" {
			return true, ""
		}
		// Remove common separators to check length
		cleaned := strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(strings.ReplaceAll(value, " ", ""), "-", ""), "(", ""), ")", "")
		cleaned = strings.TrimPrefix(cleaned, "+")

		if !phoneRegex.MatchString(value) {
			return false, "Please enter a valid phone number"
		}

		if len(cleaned) < 10 || len(cleaned) > 15 {
			return false, "Phone number must be between 10 and 15 digits"
		}

		return true, ""
	}
}

// Simplifies creating custom validationv callaback without injecting the context
func Custom[T any](validationFunc func(value string) (bool, string)) ValidationCallback[T] {
	return func(ctx *context.FieldContext[T], value string) (bool, string) {
		return validationFunc(value)
	}
}
