package auth

import (
	"reflect"
)

type Policy interface{}

// policyRegistry maps model types to their policies
var policyRegistry = map[reflect.Type]Policy{}

// RegisterPolicy associates a model type with a policy
func RegisterPolicy(model interface{}, policy Policy) {
	t := reflect.TypeOf(model)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	policyRegistry[t] = policy
}

// getPolicy retrieves the policy for a given model (if any)
func getPolicy(model interface{}) (Policy, bool) {
	t := reflect.TypeOf(model)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}
	policy, ok := policyRegistry[t]
	return policy, ok
}
