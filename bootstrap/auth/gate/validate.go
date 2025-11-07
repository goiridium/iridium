package gate

import (
	"fmt"
	"regexp"
	"strings"
)

var (
	// Valid gate/ability name pattern: lowercase letters, underscores, hyphens
	// Examples: "view", "view-any", "create_post", "manage_users"
	gateNamePattern = regexp.MustCompile(`^[a-z][a-z0-9_-]*$`)
)

// NameGuard validates and normalizes gate/ability names
// Panics if the name is invalid in development mode.
func NameGuard(name string) string {
	if name == "" {
		panic("gate: ability name cannot be empty")
	}

	// Check for invalid characters
	if !gateNamePattern.MatchString(name) {
		panic(fmt.Sprintf(
			"gate: invalid ability name '%s'. Must start with lowercase letter and contain only lowercase letters, numbers, underscores, and hyphens",
			name,
		))
	}

	// Check length (reasonable limit)
	if len(name) > 64 {
		panic(fmt.Sprintf("gate: ability name '%s' is too long (max 64 characters)", name))
	}

	// Reserved words that could cause confusion
	reserved := []string{"before", "after", "any", "none", "all"}
	for _, r := range reserved {
		if name == r {
			panic(fmt.Sprintf("gate: ability name '%s' is reserved", name))
		}
	}

	return name
}

// AbilityToMethodName converts an ability name to a method name
// Examples: "view" -> "View", "view-any" -> "ViewAny", "create_post" -> "CreatePost"
func AbilityToMethodName(ability string) string {
	ability = NameGuard(ability) // Validate first

	// Replace hyphens and underscores with spaces, then title case
	ability = strings.ReplaceAll(ability, "-", " ")
	ability = strings.ReplaceAll(ability, "_", " ")

	words := strings.Fields(ability)
	for i, word := range words {
		words[i] = strings.Title(word)
	}

	return strings.Join(words, "")
}
