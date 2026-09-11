package policy

import (
	"fmt"
	"reflect"
	"unicode"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
)

// ValidatePolicyMethods checks if a policy has properly named methods
// Call this during development/testing to catch issues early
func ValidatePolicyMethods(policy Policy) []error {
	var errors []error

	policyValue := reflect.ValueOf(policy)
	policyType := policyValue.Type()

	for method := range policyType.Methods() {

		// Skip Before/After hooks
		if method.Name == "Before" || method.Name == "After" {
			continue
		}

		// Check if method name is properly capitalized
		if err := PolicyMethodNameGuard(method.Name); err != nil {
			errors = append(errors, fmt.Errorf("method %s: %w", method.Name, err))
		}

		// Check signature
		if method.Type.NumOut() != 1 {
			errors = append(errors, fmt.Errorf("method %s must return exactly one value", method.Name))
		}

		// Check first param is context
		if method.Type.NumIn() < 2 { // 0=receiver, 1=first param
			errors = append(errors, fmt.Errorf("method %s must accept at least context parameter", method.Name))
		}
	}

	return errors
}

// PolicyMethodNameGuard validates policy method names
// This checks the actual Go method name (should be PascalCase)
func PolicyMethodNameGuard(methodName string) error {
	if methodName == "" {
		return fmt.Errorf("policy method name cannot be empty")
	}

	// Must start with uppercase (exported)
	if !unicode.IsUpper(rune(methodName[0])) {
		return fmt.Errorf(
			"policy method '%s' must be exported (start with uppercase letter). Did you mean '%s'?",
			methodName,
			cases.Title(language.AmericanEnglish).String(methodName),
		)
	}

	return nil
}
