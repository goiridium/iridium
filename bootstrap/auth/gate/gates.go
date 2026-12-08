package gate

import (
	"fmt"
	"reflect"
	"sync"

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/bootstrap/auth/policy"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/logger"
)

type GateFunc func(ctx ctxbase.CustomContext, args ...any) bool
type SimpleGateFunc func(ctx ctxbase.CustomContext) bool

type TypedGateFunc[Ctx ctxbase.CustomContext, User user.IUser, Arg any] func(ctx Ctx, user User, arg Arg) bool
type TypedSimpleGateFunc[Ctx ctxbase.CustomContext, User user.IUser] func(ctx Ctx, user User) bool

var (
	gates   = map[string]GateFunc{}
	gatesMu sync.RWMutex
)

// DefineGate defines a global gate (Laravel Gate::define). Defining a name
// twice panics, whenever it happens: in an init function, before NewApp, the
// second gate would otherwise replace the first without a word.
func DefineGate(name string, fn GateFunc) {
	gatesMu.Lock()
	defer gatesMu.Unlock()
	if _, defined := gates[name]; defined {
		panic(fmt.Sprintf("gate %q is already defined: give each gate its own name", name))
	}
	gates[name] = fn
}

// DefineSimpleGate defines a gate that doesn't need a target
func DefineSimpleGate(name string, fn SimpleGateFunc) {
	DefineGate(name, func(ctx ctxbase.CustomContext, args ...any) bool {
		return fn(ctx)
	})
}

func DefineTypedGate[Ctx ctxbase.CustomContext, User user.IUser, Arg any](name string, gateFunc TypedGateFunc[Ctx, User, Arg]) {
	DefineGate(name, func(ctx ctxbase.CustomContext, args ...any) bool {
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
		typedUser, typedCtx, ok := typedGateSubjects[Ctx, User](ctx)
		if !ok {
			return false
		}
		return gateFunc(typedCtx, typedUser, target)
	})
}

// DefineSimpleTypedGate defines a typed gate that takes no target, so it is
// checked with Can(ctx, name).
func DefineSimpleTypedGate[Ctx ctxbase.CustomContext, User user.IUser](name string, fn TypedSimpleGateFunc[Ctx, User]) {
	DefineGate(name, func(ctx ctxbase.CustomContext, _ ...any) bool {
		typedUser, typedCtx, ok := typedGateSubjects[Ctx, User](ctx)
		if !ok {
			return false
		}
		return fn(typedCtx, typedUser)
	})
}

// typedGateSubjects resolves the typed user and context for a typed gate. A
// request without an authenticated user is simply denied; type mismatches are
// gate configuration errors and assert.
func typedGateSubjects[Ctx ctxbase.CustomContext, User user.IUser](ctx ctxbase.CustomContext) (User, Ctx, bool) {
	var zeroUser User
	var zeroCtx Ctx

	// Check provided user matches globally defined user type
	factory := user.UserFactory
	if factory == nil {
		logger.Assert("No user type registered... Please call user.RegisterType in your app.")
		return zeroUser, zeroCtx, false
	}
	if reflect.TypeOf(zeroUser) != reflect.TypeOf(factory()) {
		logger.Assert("User type mismatch... Please check your gate definition and your globally defined user type.")
		return zeroUser, zeroCtx, false
	}

	current, _ := ctx.User()
	if user.IsNil(current) {
		return zeroUser, zeroCtx, false
	}
	typedUser, ok := current.(User)
	if !ok {
		logger.Assert("User type mismatch... Please check your gate definition.")
		return zeroUser, zeroCtx, false
	}

	typedCtx, ok := ctx.(Ctx)
	if !ok {
		logger.Assert("Context type mismatch... Please check your gate definition.")
		return zeroUser, zeroCtx, false
	}
	return typedUser, typedCtx, true
}

// Can checks if user is authorized for an ability on a target model
func Can(ctx ctxbase.CustomContext, ability string, args ...any) bool {
	return check(ctx, ability, args...).Allowed
}

// Cannot is the inverse of Can
func Cannot(ctx ctxbase.CustomContext, ability string, args ...any) bool {
	return !Can(ctx, ability, args...)
}

// Any checks if user has any of the given abilities
func Any(ctx ctxbase.CustomContext, abilities []string, args ...any) bool {
	for _, ability := range abilities {
		if Can(ctx, ability, args...) {
			return true
		}
	}
	return false
}

// Inspect returns a Response object with detailed authorization info
func Inspect(ctx ctxbase.CustomContext, ability string, args ...any) auth.Response {
	return check(ctx, ability, args...)
}

// HasAbilities checks if user has all the given abilities
func HasAbilities(ctx ctxbase.CustomContext, abilities []string, args ...any) bool {
	for _, ability := range abilities {
		if Cannot(ctx, ability, args...) {
			return false
		}
	}
	return true
}

func check(ctx ctxbase.CustomContext, ability string, args ...any) auth.Response {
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

			// Run the policy's check for the ability with all args
			response, defined := policy.Check(p, ability, ctx, args...)
			if defined {
				return response
			}

			// Check After hook if the policy has no check for the ability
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
		return runGate(gateFn, ctx, ability, args...)
	}

	// 3. No gate or policy found
	return auth.Deny(fmt.Sprintf("No authorization defined for ability '%s'", ability))
}

// runGate runs a gate's callback. A callback that panics denies the ability,
// as a policy check that panics does, instead of failing the request; the
// panic is logged, since a typed gate's type check panics in development.
func runGate(gateFn GateFunc, ctx ctxbase.CustomContext, ability string, args ...any) (response auth.Response) {
	defer func() {
		if r := recover(); r != nil {
			logger.Error("gate %q panicked, so it denied access: %v", ability, r)
			response = auth.Deny(fmt.Sprintf("Gate '%s' panicked: %v", ability, r))
		}
	}()
	if gateFn(ctx, args...) {
		return auth.Allow(fmt.Sprintf("Gate '%s' allowed access", ability))
	}
	return auth.Deny(fmt.Sprintf("Gate '%s' denied access", ability))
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
