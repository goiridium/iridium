package gate

import (
	"fmt"
	"reflect"
	"sync"

	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/bootstrap/auth/policy"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/logger"
)

type GateFunc func(ctx context.CustomContext, args ...interface{}) bool
type SimpleGateFunc func(ctx context.CustomContext) bool

type TypedGateFunc[Ctx context.CustomContext, User auth.IUser, Arg any] func(ctx Ctx, user User, arg Arg) bool
type TypedSimpleGateFunc[Ctx context.CustomContext, User auth.IUser] func(ctx Ctx, user User) bool

var (
	gates   = map[string]GateFunc{}
	gatesMu sync.RWMutex
)

// DefineGate defines a global gate (Laravel Gate::define)
func DefineGate(name string, fn GateFunc) {
	gatesMu.Lock()
	defer gatesMu.Unlock()
	if gates[name] != nil {
		logger.Assert("Gate '%s' already defined", name)
	}
	gates[name] = fn
}

// DefineSimpleGate defines a gate that doesn't need a target
func DefineSimpleGate(name string, fn SimpleGateFunc) {
	DefineGate(name, func(ctx context.CustomContext, args ...interface{}) bool {
		return fn(ctx)
	})
}

func DefineTypedGate[Ctx context.CustomContext, User auth.IUser, Arg any](name string, gateFunc TypedGateFunc[Ctx, User, Arg]) {
	DefineGate(name, func(ctx context.CustomContext, args ...interface{}) bool {
		if len(args) == 0 {
			logger.Assert("Target not provided... Please check your gate definition.")
			return false
		}
		// cast target
		target, ok := args[0].(Arg)
		if !ok {
			logger.Assert("Target type mismatch... Please check your gate definition.")
			return false
		}

		// Check provided user matches globally defined user type
		var zero User
		if reflect.TypeOf(zero) != reflect.TypeOf(auth.UserFactory()) {
			logger.Assert("User type mismatch... Please check your gate definition and your globally defined user type.")
			return false
		}

		// cast user
		user, ok := ctx.UserPtr().(User)

		//cast ctx
		targetCtx, ok := ctx.(Ctx)
		if !ok {
			logger.Assert("Context type mismatch... Please check your gate definition.")
			return false
		}
		return gateFunc(targetCtx, user, target)
	})
}

func DefineSimpleTypedGate[Ctx context.CustomContext, User auth.IUser](name string, fn TypedSimpleGateFunc[Ctx, User]) {
	DefineTypedGate(name, func(ctx context.CustomContext, user User, target any) bool {
		// Check provided user matches globally defined user type
		var zero User
		if reflect.TypeOf(zero) != reflect.TypeOf(auth.UserFactory()) {
			logger.Assert("User type mismatch... Please check your gate definition and your globally defined user type.")
			return false
		}

		// cast user
		user, ok := ctx.UserPtr().(User)

		//cast ctx
		targetCtx, ok := ctx.(Ctx)
		if !ok {
			logger.Assert("Context type mismatch... Please check your gate definition.")
			return false
		}
		return fn(targetCtx, user)
	})
}

// Can checks if user is authorized for an ability on a target model
func Can(ctx context.CustomContext, ability string, args ...interface{}) bool {
	return check(ctx, ability, args...).Allowed
}

// Cannot is the inverse of Can
func Cannot(ctx context.CustomContext, ability string, args ...interface{}) bool {
	return !Can(ctx, ability, args...)
}

// Any checks if user has any of the given abilities
func Any(ctx context.CustomContext, abilities []string, args ...interface{}) bool {
	for _, ability := range abilities {
		if Can(ctx, ability, args...) {
			return true
		}
	}
	return false
}

//// Authorize checks authorization and returns an error if denied
//func Authorize(ctx context.CustomContext, ability string, target interface{}) error {
//	response := check(ctx, ability, target)
//	if !response.Allowed {
//		if response.Message != "" {
//			return fmt.Errorf("%s", response.Message)
//		}
//		return fmt.Errorf("unauthorized to %s", ability)
//	}
//	return nil
//}

// Inspect returns a Response object with detailed authorization info
func Inspect(ctx context.CustomContext, ability string, args ...interface{}) auth.Response {
	return check(ctx, ability, args...)
}

// ForUser checks abilities for a specific user (bypass ctx.User())
//func ForUser(ctx context.CustomContext, user interface{}, ability string, target interface{}) bool {
//	// Create a new context with the specified user
//	newCtx := &context.Context{
//		Request: ctx.GetRequest(),
//		Writer:  ctx.GetWriter(),
//	}
//	// This requires your context package to support setting user
//	// For now, we'll use the existing context
//	// You may need to add a SetUser method to your Context
//	return Can(newCtx, ability, target)
//}

// HasAbilities checks if user has all the given abilities
func HasAbilities(ctx context.CustomContext, abilities []string, args ...interface{}) bool {
	for _, ability := range abilities {
		if Cannot(ctx, ability, args...) {
			return false
		}
	}
	return true
}

func check(ctx context.CustomContext, ability string, args ...interface{}) auth.Response {
	// 1. Try model Policy first (if target provided)
	if len(args) > 0 && args[0] != nil {
		target := args[0]
		if p, ok := policy.GetPolicyFor(target); ok {
			// Check Before hook first
			if policyWithBefore, ok := p.(policy.PolicyWithBefore); ok {
				if result := policyWithBefore.Before(ctx, ability); result != nil {
					if *result {
						return auth.Allow("Allowed by policy Before hook")
					}
					return auth.Deny("Denied by policy Before hook")
				}
			}

			// Try to call the ability method - pass all args
			response, found := policy.CallPolicyMethod(p, ability, ctx, args...)
			if found {
				return response
			}

			// Check After hook if method not found
			if policyWithAfter, ok := p.(policy.PolicyWithAfter); ok {
				if policyWithAfter.After(ctx, ability, false) {
					return auth.Allow("Allowed by policy After hook")
				}
			}

			// Policy exists but didn't handle this ability, don't fall through to gates
			return auth.Deny(fmt.Sprintf("Policy found but ability '%s' not defined", ability))
		}
	}

	// 2. Try global Gate as fallback (only if no policy found)
	gatesMu.RLock()
	gateFn, hasGate := gates[ability]
	gatesMu.RUnlock()

	if hasGate {
		if gateFn(ctx, args...) {
			return auth.Allow(fmt.Sprintf("Gate '%s' allowed access", ability))
		}
		return auth.Deny(fmt.Sprintf("Gate '%s' denied access", ability))
	}

	// 3. No gate or policy found
	return auth.Deny(fmt.Sprintf("No authorization defined for ability '%s'", ability))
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
