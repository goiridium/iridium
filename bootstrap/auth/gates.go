package auth

import (
	"unicode"
)

// GateFunc: user-defined app-wide permission check
type GateFunc[User any, Args any] func(user User, args Args) bool

var gates = map[string]any{}

func Define[User IUser, Args any](name string, fn GateFunc[User, Args]) {
	gates[name] = fn
}

func Check[User IUser, Args any](name string, user User, args Args) bool {

	if g, ok := gates[name].(GateFunc[User, Args]); ok {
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
