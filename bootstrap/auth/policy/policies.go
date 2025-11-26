package policy

import (
	"fmt"
	"reflect"
	"sync"
	"unicode"

	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/core"
	"github.com/iridiumgo/iridium/core/context"
)

// Policy is the base interface for all policies (can be empty for type checking)
type Policy interface{}

// PolicyWithBefore allows a policy to run logic before any ability check
// Return true to allow, false to deny, nil to continue to ability methods
type PolicyWithBefore interface {
	Before(ctx context.CustomContext, ability string) *bool
}

// PolicyWithAfter allows a policy to run logic if no ability method is found
type PolicyWithAfter interface {
	After(ctx context.CustomContext, ability string, result bool) bool
}

var (
	policyRegistry   = map[reflect.Type]Policy{}
	policyRegistryMu sync.RWMutex
)

// RegisterPolicy associates a model type with a policy instance
func RegisterPolicy(model interface{}, policy Policy) {
	policyRegistryMu.Lock()
	defer policyRegistryMu.Unlock()

	t := reflect.TypeOf(model)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	policyRegistry[t] = policy
	// If environment is development mode, we should validate this for users.
}

// RegisterPolicies registers multiple policies at once
func RegisterPolicies(policies map[interface{}]Policy) {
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
func GetPolicyFor(model interface{}) (Policy, bool) {
	policyRegistryMu.RLock()
	defer policyRegistryMu.RUnlock()

	t := reflect.TypeOf(model)
	if t.Kind() == reflect.Ptr {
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

	if modelType.Kind() == reflect.Ptr {
		modelType = modelType.Elem()
	}
	policy, ok := policyRegistry[modelType]
	return policy, ok
}

// HasPolicy checks if a policy is registered for the given model
func HasPolicy(model interface{}) bool {
	_, ok := GetPolicyFor(model)
	return ok
}

// CallPolicyMethod attempts to call a policy method using reflection
func CallPolicyMethod(policy Policy, ability string, ctx context.CustomContext, args ...interface{}) (auth.Response, bool) {
	methodName := capitalize(ability)
	policyValue := reflect.ValueOf(policy)
	method := policyValue.MethodByName(methodName)

	if !method.IsValid() {
		return auth.Response{}, false
	}

	// Validate method signature
	methodType := method.Type()
	expectedParams := len(args)

	if methodType.NumIn() != expectedParams {
		return auth.Deny(fmt.Sprintf("Policy method %s expected %d parameters but got %d", methodName, methodType.NumIn(), expectedParams)), true
	}
	if methodType.NumOut() != 1 {
		return auth.Deny(fmt.Sprintf("Policy method %s must return exactly one value", methodName)), true
	}

	// Build arguments - context first, then all provided args
	methodArgs := []reflect.Value{reflect.ValueOf(ctx)}
	for i, arg := range args {
		if arg == nil {
			return auth.Deny(fmt.Sprintf("Policy method %s received nil argument at position %d", methodName, i+1)), true
		}
		methodArgs = append(methodArgs, reflect.ValueOf(arg))
	}

	// Call method with panic recovery
	var results []reflect.Value
	func() {
		defer func() {
			if r := recover(); r != nil {
				results = []reflect.Value{reflect.ValueOf(auth.Deny(fmt.Sprintf("Policy method %s panicked: %v", methodName, r)))}
			}
		}()
		results = method.Call(methodArgs)
	}()

	if len(results) == 0 {
		return auth.Deny(fmt.Sprintf("Policy method %s returned no value", methodName)), true
	}

	result := results[0]

	// Handle Response return type
	if result.Type() == reflect.TypeOf(auth.Response{}) {
		return result.Interface().(auth.Response), true
	}

	// Handle bool return type
	if result.Kind() == reflect.Bool {
		if result.Bool() {
			return auth.Allow(), true
		}
		return auth.Deny(fmt.Sprintf("Policy method %s denied access", methodName)), true
	}

	// Handle *bool return type
	if result.Kind() == reflect.Ptr && result.Elem().Kind() == reflect.Bool {
		if result.IsNil() {
			return auth.Response{}, false // Continue to next check
		}
		if result.Elem().Bool() {
			return auth.Allow(), true
		}
		return auth.Deny(fmt.Sprintf("Policy method %s denied access", methodName)), true
	}

	return auth.Deny(fmt.Sprintf("Policy method %s returned unexpected type %v", methodName, result.Type())), true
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

// capitalize converts first character to uppercase
func capitalize(s string) string {
	if s == "" {
		return s
	}
	runes := []rune(s)
	runes[0] = unicode.ToUpper(runes[0])
	return string(runes)
}
