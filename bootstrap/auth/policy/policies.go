package policy

import (
	"net/http"
	"reflect"
	"runtime/debug"
	"sync"

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/core/report"
)

// Policy decides the abilities on one model type. The gate calls Authorize
// with the ability's name and the arguments the check was given, the model
// first. defined is false when the policy has no check for the ability; the
// gate then asks the policy's After hook, if it has one, and otherwise denies.
//
// Build a policy with For, or implement Authorize with a switch on the
// ability. Policies are called directly, never looked up by name through
// reflection, so an app that checks them keeps Go's dead-code elimination of
// unused methods.
type Policy interface {
	Authorize(ctx ctxbase.CustomContext, ability string, args ...any) (response auth.Response, defined bool)
}

// PolicyWithBefore allows a policy to run logic before any ability check
// Return true to allow, false to deny, nil to continue to ability methods
type PolicyWithBefore interface {
	Before(ctx ctxbase.CustomContext, ability string) *bool
}

// PolicyWithAfter lets a policy decide an ability it has no check for. After
// runs only then, with result false (the ability is otherwise denied); return
// true to allow it. It doesn't run after a check the policy has.
type PolicyWithAfter interface {
	After(ctx ctxbase.CustomContext, ability string, result bool) bool
}

var (
	policyRegistry   = map[reflect.Type]Policy{}
	policyRegistryMu sync.RWMutex
)

// RegisterPolicy associates a model type with a policy instance
func RegisterPolicy(model any, policy Policy) {
	policyRegistryMu.Lock()
	defer policyRegistryMu.Unlock()

	t := reflect.TypeOf(model)
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	policyRegistry[t] = policy
}

// RegisterPolicies registers multiple policies at once
func RegisterPolicies(policies map[any]Policy) {
	for model, policy := range policies {
		RegisterPolicy(model, policy)
	}
}

// RegisterTypedPolicy is a type-safe way to register policies
func RegisterTypedPolicy[T core.Model](policy Policy) {
	var model T
	RegisterPolicy(model, policy)
}

// GetPolicy retrieves the policy for a given model instance
func GetPolicyFor(model any) (Policy, bool) {
	policyRegistryMu.RLock()
	defer policyRegistryMu.RUnlock()

	t := reflect.TypeOf(model)
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	policy, ok := policyRegistry[t]
	return policy, ok
}

// GetPolicyForType retrieves the policy for a given type
func GetPolicyByType[Type any]() (Policy, bool) {
	policyRegistryMu.RLock()
	defer policyRegistryMu.RUnlock()

	var zero Type
	modelType := reflect.TypeOf(zero)

	if modelType.Kind() == reflect.Pointer {
		modelType = modelType.Elem()
	}
	policy, ok := policyRegistry[modelType]
	return policy, ok
}

// HasPolicy checks if a policy is registered for the given model
func HasPolicy(model any) bool {
	_, ok := GetPolicyFor(model)
	return ok
}

// Check runs the policy's check for an ability, as the gate does, without the
// registry or the Before and After hooks. A check that panics denies, and the
// panic is reported (config ErrorReporter).
func Check(policy Policy, ability string, ctx ctxbase.CustomContext, args ...any) (response auth.Response, defined bool) {
	defer func() {
		if r := recover(); r != nil {
			var request *http.Request
			if ctx != nil {
				request = ctx.GetRequest()
			}
			report.Errorf(request, "policy check for %q denied access: %w", ability, &report.Panic{Value: r, Stack: debug.Stack()})
			response, defined = auth.Deny(""), true
		}
	}()
	return policy.Authorize(ctx, ability, args...)
}

// GetRegisteredPolicies returns all registered model types (for debugging)
func GetRegisteredPolicies() []reflect.Type {
	policyRegistryMu.RLock()
	defer policyRegistryMu.RUnlock()

	types := make([]reflect.Type, 0, len(policyRegistry))
	for t := range policyRegistry {
		types = append(types, t)
	}
	return types
}

// Model policies //

// ModelPolicy is a Policy for model type T, built from one check per ability.
// A check receives the model as *T whether the gate was given a T or a *T, and
// a nil *T as nil (a create check may be asked with no record).
//
//	policy.RegisterTypedPolicy[Order](policy.For[Order]().
//		Ability("view", orders.View).
//		Ability("delete", orders.Delete))
type ModelPolicy[T any] struct {
	checks map[string]func(ctx ctxbase.CustomContext, model *T, args []any) auth.Response
	before func(ctx ctxbase.CustomContext, ability string) *bool
	after  func(ctx ctxbase.CustomContext, ability string, result bool) bool
}

// For starts a policy for model type T. Add its abilities with Ability and
// AbilityResponse, then register it with RegisterTypedPolicy.
func For[T any]() *ModelPolicy[T] {
	return &ModelPolicy[T]{checks: map[string]func(ctxbase.CustomContext, *T, []any) auth.Response{}}
}

// Ability defines the check for an ability: true allows it, false denies it.
// The name is matched exactly, so "view-any" and "viewAny" are different
// abilities.
func (p *ModelPolicy[T]) Ability(ability string, check func(ctx ctxbase.CustomContext, model *T) bool) *ModelPolicy[T] {
	p.checks[ability] = func(ctx ctxbase.CustomContext, model *T, _ []any) auth.Response {
		return auth.AllowIf(check(ctx, model))
	}
	return p
}

// AbilityResponse defines the check for an ability that says why it refuses
// (auth.Deny(message, code)) or how (auth.DenyAsNotFound), or that takes the
// arguments given to the gate after the model.
func (p *ModelPolicy[T]) AbilityResponse(ability string, check func(ctx ctxbase.CustomContext, model *T, args ...any) auth.Response) *ModelPolicy[T] {
	p.checks[ability] = func(ctx ctxbase.CustomContext, model *T, args []any) auth.Response {
		return check(ctx, model, args...)
	}
	return p
}

// BeforeFn runs ahead of every ability on the policy. Return a pointer to true
// or false to decide right away, or nil to carry on to the ability's check.
func (p *ModelPolicy[T]) BeforeFn(fn func(ctx ctxbase.CustomContext, ability string) *bool) *ModelPolicy[T] {
	p.before = fn
	return p
}

// AfterFn runs when the policy has no check for an ability, with result
// false (the ability is otherwise denied). Return true to allow it anyway. It
// doesn't run after the policy's own checks; use BeforeFn to decide ahead of
// them.
func (p *ModelPolicy[T]) AfterFn(fn func(ctx ctxbase.CustomContext, ability string, result bool) bool) *ModelPolicy[T] {
	p.after = fn
	return p
}

// Before implements PolicyWithBefore with the BeforeFn callback.
func (p *ModelPolicy[T]) Before(ctx ctxbase.CustomContext, ability string) *bool {
	if p.before == nil {
		return nil
	}
	return p.before(ctx, ability)
}

// After implements PolicyWithAfter with the AfterFn callback.
func (p *ModelPolicy[T]) After(ctx ctxbase.CustomContext, ability string, result bool) bool {
	if p.after == nil {
		return false
	}
	return p.after(ctx, ability, result)
}

// Authorize implements Policy.
func (p *ModelPolicy[T]) Authorize(ctx ctxbase.CustomContext, ability string, args ...any) (auth.Response, bool) {
	check, ok := p.checks[ability]
	if !ok {
		return auth.Response{}, false
	}
	if len(args) == 0 {
		logger.Error("policy check for %q was given no model, so it denied access", ability)
		return auth.Deny(""), true
	}
	var model *T
	switch target := args[0].(type) {
	case *T:
		model = target
	case T:
		model = &target
	default:
		var zero T
		logger.Error("policy check for %q expects a %T, got %T, so it denied access", ability, zero, args[0])
		return auth.Deny(""), true
	}
	return check(ctx, model, args[1:]), true
}
