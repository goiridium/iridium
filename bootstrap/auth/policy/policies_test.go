package policy

import (
	"net/http/httptest"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/core/context"
)

type policyTarget struct{}

type invocationPolicy struct {
	called bool
}

func (p *invocationPolicy) View(ctx *context.Context, target *policyTarget) bool {
	p.called = ctx != nil && target != nil
	return p.called
}

func (p *invocationPolicy) Optional(ctx *context.Context, target *policyTarget) *bool {
	return nil
}

func TestCallPolicyMethodIncludesContextInSignature(t *testing.T) {
	request := httptest.NewRequest("GET", "/", nil)
	response := httptest.NewRecorder()
	ctx := context.NewContext(request, response)
	target := &policyTarget{}
	policy := &invocationPolicy{}

	result, found := CallPolicyMethod(policy, "view", &ctx, target)

	if !found {
		t.Fatal("expected policy method to be found")
	}
	if !result.Allowed {
		t.Fatalf("expected policy method to allow access, got %q", result.Message)
	}
	if !policy.called {
		t.Fatal("expected policy method to be invoked")
	}
}

func TestCallPolicyMethodAllowsNilBoolToContinue(t *testing.T) {
	request := httptest.NewRequest("GET", "/", nil)
	response := httptest.NewRecorder()
	ctx := context.NewContext(request, response)

	result, found := CallPolicyMethod(&invocationPolicy{}, "optional", &ctx, &policyTarget{})

	if found {
		t.Fatalf("expected nil policy result to continue, got %#v", result)
	}
}

func TestCallPolicyMethodRejectsInvalidParameterCount(t *testing.T) {
	request := httptest.NewRequest("GET", "/", nil)
	response := httptest.NewRecorder()
	ctx := context.NewContext(request, response)

	result, found := CallPolicyMethod(&invocationPolicy{}, "view", &ctx)

	if !found {
		t.Fatal("expected policy method to be found")
	}
	if result.Allowed {
		t.Fatal("expected invalid signature invocation to be denied")
	}
	if result == (auth.Response{}) {
		t.Fatal("expected a denial response")
	}
}
