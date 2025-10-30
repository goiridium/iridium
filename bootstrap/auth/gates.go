package auth

import (
	"fmt"
	"reflect"

	"github.com/iridiumgo/iridium/core/context"
)

// GateFunc: user-defined app-wide permission check
type GateFunc func(ctx *context.Context, args ...interface{}) bool

var gates = map[string]GateFunc{}

// Define a new Gate (like Gate::define in Laravel)
func DefineGate(name string, fn GateFunc) {
	gates[name] = fn
}

// Can checks if user is authorized for an ability on a target model or context
func Can(ctx *context.Context, ability string, target interface{}) bool {
	// 1. Try global Gate
	if gateFn, ok := gates[ability]; ok {
		return gateFn(ctx, target)
	}

	// 2. Try model Policy
	if target != nil {
		if policy, ok := getPolicy(target); ok {
			method := reflect.ValueOf(policy).MethodByName(capitalize(ability))
			if method.IsValid() {
				results := method.Call([]reflect.Value{
					reflect.ValueOf(ctx),
					reflect.ValueOf(target),
				})
				if len(results) > 0 {
					if ok := results[0].Bool(); ok {
						return ok
					}
				}
				return false
			}
		}
	}

	fmt.Printf("⚠️ No gate or policy found for ability '%s'\n", ability)
	return false
}

// Helper variants
func Cannot(ctx *context.Context, ability string, target interface{}) bool {
	return !Can(ctx, ability, target)
}

func Authorize(ctx *context.Context, ability string, target interface{}) error {
	if !Can(ctx, ability, target) {
		return fmt.Errorf("unauthorized to %s", ability)
	}
	return nil
}

// Utility
func capitalize(s string) string {
	if s == "" {
		return s
	}
	runes := []rune(s)
	runes[0] = []rune(string(runes[0]))[0] - 32 // crude uppercase
	return string(runes)
}
