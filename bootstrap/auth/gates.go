package auth

import (
	"unicode"
)

// GateFunc: user-defined app-wide permission check
type GateFunc[Args any] func(user *IUser, args Args) bool

var gates = map[string]any{}

func Define[Args any](name string, fn GateFunc[Args]) {
	gates[name] = fn
}

func Check[Args any](name string, user *IUser, args Args) bool {
	if g, ok := gates[name].(GateFunc[Args]); ok {
		return g(user, args)
	}
	panic("gate not found or argument type mismatch")
}

// Utility
func capitalize(s string) string {
	if s == "" {
		return s
	}
	runes := []rune(s)
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}
