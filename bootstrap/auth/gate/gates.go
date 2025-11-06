package gate

import (
	"fmt"
	"sync"

	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/bootstrap/auth/policy"
	"github.com/iridiumgo/iridium/core/context"
)

// GateFunc: user-defined app-wide permission check
type GateFunc func(ctx context.CustomContext, args ...interface{}) bool

// TypedGateFunc: type-safe gate function (no target needed)
type TypedGateFunc func(ctx context.CustomContext) bool

// TypedGateFuncWithTarget: type-safe gate function with typed target
type TypedGateFuncWithTarget[T any] func(ctx context.CustomContext, target T) bool

var (
	gates   = map[string]GateFunc{}
	gatesMu sync.RWMutex
)

// DefineGate defines a global gate (Laravel Gate::define)
func DefineGate(name string, fn GateFunc) {
	gatesMu.Lock()
	defer gatesMu.Unlock()
	gates[name] = fn
}

// DefineSimpleGate defines a gate that doesn't need a target
func DefineSimpleGate(name string, fn TypedGateFunc) {
	DefineGate(name, func(ctx context.CustomContext, args ...interface{}) bool {
		return fn(ctx)
	})
}

// DefineTypedGate defines a type-safe gate with a specific target type
func DefineTypedGate[T any](name string, fn TypedGateFuncWithTarget[T]) {
	DefineGate(name, func(ctx context.CustomContext, args ...interface{}) bool {
		if len(args) == 0 {
			return false
		}
		target, ok := args[0].(T)
		if !ok {
			return false
		}
		return fn(ctx, target)
	})
}

// Can checks if user is authorized for an ability on a target model
func Can(ctx context.CustomContext, ability string, target interface{}) bool {
	return check(ctx, ability, target).Allowed
}

// Cannot is the inverse of Can
func Cannot(ctx context.CustomContext, ability string, target interface{}) bool {
	return !Can(ctx, ability, target)
}

// Any checks if user has any of the given abilities
func Any(ctx context.CustomContext, abilities []string, target interface{}) bool {
	for _, ability := range abilities {
		if Can(ctx, ability, target) {
			return true
		}
	}
	return false
}

// None checks if user has none of the given abilities
func None(ctx context.CustomContext, abilities []string, target interface{}) bool {
	return !Any(ctx, abilities, target)
}

// Check is an alias for Can
func Check(ctx context.CustomContext, ability string, target interface{}) bool {
	return Can(ctx, ability, target)
}

// Allows is an alias for Can
func Allows(ctx context.CustomContext, ability string, target interface{}) bool {
	return Can(ctx, ability, target)
}

// Denies is an alias for Cannot
func Denies(ctx context.CustomContext, ability string, target interface{}) bool {
	return Cannot(ctx, ability, target)
}

// Authorize checks authorization and returns an error if denied
func Authorize(ctx context.CustomContext, ability string, target interface{}) error {
	response := check(ctx, ability, target)
	if !response.Allowed {
		if response.Message != "" {
			return fmt.Errorf("%s", response.Message)
		}
		return fmt.Errorf("unauthorized to %s", ability)
	}
	return nil
}

// Inspect returns a Response object with detailed authorization info
func Inspect(ctx context.CustomContext, ability string, target interface{}) auth.Response {
	return check(ctx, ability, target)
}

// ForUser checks abilities for a specific user (bypass ctx.User())
func ForUser(ctx context.CustomContext, user interface{}, ability string, target interface{}) bool {
	// Create a new context with the specified user
	newCtx := &context.Context{
		Request: ctx.GetRequest(),
		Writer:  ctx.GetWriter(),
	}
	// This requires your context package to support setting user
	// For now, we'll use the existing context
	// You may need to add a SetUser method to your Context
	return Can(newCtx, ability, target)
}

// HasAbilities checks if user has all the given abilities
func HasAbilities(ctx context.CustomContext, abilities []string, target interface{}) bool {
	for _, ability := range abilities {
		if !Can(ctx, ability, target) {
			return false
		}
	}
	return true
}

// check is the internal authorization checker that returns a Response
func check(ctx context.CustomContext, ability string, target interface{}) auth.Response {
	// 1. Try global Gate first
	gatesMu.RLock()
	gateFn, hasGate := gates[ability]
	gatesMu.RUnlock()

	if hasGate {
		if gateFn(ctx, target) {
			return auth.Allow()
		}
		return auth.Deny(fmt.Sprintf("Gate '%s' denied access", ability))
	}

	// 2. Try model Policy
	if target != nil {
		if p, ok := policy.GetPolicy(target); ok {
			// Check Before hook first
			if policyWithBefore, ok := p.(policy.PolicyWithBefore); ok {
				if result := policyWithBefore.Before(ctx, ability); result != nil {
					if *result {
						return auth.Allow("Allowed by policy Before hook")
					}
					return auth.Deny("Denied by policy Before hook")
				}
			}

			// Try to call the ability method
			response, found := policy.CallPolicyMethod(p, ability, ctx, target)
			if found {
				return response
			}

			// Check After hook if method not found
			if policyWithAfter, ok := p.(policy.PolicyWithAfter); ok {
				if policyWithAfter.After(ctx, ability, false) {
					return auth.Allow("Allowed by policy After hook")
				}
			}
		}
	}

	// 3. No gate or policy found
	return auth.Deny(fmt.Sprintf("No gate or policy found for ability '%s'", ability))
}

// GetDefinedGates returns all defined gate names (for debugging)
func GetDefinedGates() []string {
	gatesMu.RLock()
	defer gatesMu.RUnlock()

	names := make([]string, 0, len(gates))
	for name := range gates {
		names = append(names, name)
	}
	return names
}

// HasGate checks if a gate is defined
func HasGate(name string) bool {
	gatesMu.RLock()
	defer gatesMu.RUnlock()
	_, ok := gates[name]
	return ok
}
