package policy

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/internal/apptest"
)

type policyTarget struct{ Owner string }

type policyErrorRecorder struct{ errors []string }

func (r *policyErrorRecorder) Debug(string, ...any) {}
func (r *policyErrorRecorder) Info(string, ...any)  {}
func (r *policyErrorRecorder) Warn(string, ...any)  {}
func (r *policyErrorRecorder) Error(msg string, args ...any) {
	r.errors = append(r.errors, fmt.Sprintf(msg, args...))
}

func newPolicyContext() *ctxbase.Context {
	ctx := ctxbase.NewContext(httptest.NewRequest("GET", "/", nil), httptest.NewRecorder())
	return &ctx
}

func TestModelPolicyRunsTheAbilitysCheckWithTheModel(t *testing.T) {
	var seen *policyTarget
	p := For[policyTarget]().Ability("view", func(ctx ctxbase.CustomContext, target *policyTarget) bool {
		seen = target
		return ctx != nil && target.Owner == "ann"
	})

	target := &policyTarget{Owner: "ann"}
	result, defined := Check(p, "view", newPolicyContext(), target)
	if !defined || !result.Allowed {
		t.Fatalf("view = %#v, defined %v; want allowed", result, defined)
	}
	if seen != target {
		t.Fatal("the check should receive the model the gate was given")
	}

	// A model passed by value reaches the check as a pointer to a copy.
	result, defined = Check(p, "view", newPolicyContext(), policyTarget{Owner: "bob"})
	if !defined || result.Allowed {
		t.Fatalf("view by value = %#v, defined %v; want denied", result, defined)
	}
}

func TestModelPolicyLeavesUnknownAbilitiesUndefined(t *testing.T) {
	p := For[policyTarget]().Ability("view", func(ctxbase.CustomContext, *policyTarget) bool { return true })

	// Names match exactly: no capitalising, and kebab-case works like any other name.
	for _, ability := range []string{"View", "update"} {
		if _, defined := Check(p, ability, newPolicyContext(), &policyTarget{}); defined {
			t.Fatalf("%q should not be defined", ability)
		}
	}
	p.Ability("view-any", func(ctxbase.CustomContext, *policyTarget) bool { return true })
	if result, defined := Check(p, "view-any", newPolicyContext(), &policyTarget{}); !defined || !result.Allowed {
		t.Fatalf("view-any = %#v, defined %v", result, defined)
	}
}

func TestModelPolicyResponsesAndExtraArguments(t *testing.T) {
	p := For[policyTarget]().AbilityResponse("transfer", func(ctx ctxbase.CustomContext, target *policyTarget, args ...any) auth.Response {
		if len(args) == 1 && args[0] == "ann" {
			return auth.Allow()
		}
		return auth.Deny("only to ann", "transfer_refused")
	})

	if result, _ := Check(p, "transfer", newPolicyContext(), &policyTarget{}, "ann"); !result.Allowed {
		t.Fatalf("transfer to ann = %#v", result)
	}
	result, _ := Check(p, "transfer", newPolicyContext(), &policyTarget{}, "bob")
	if result.Allowed || result.Code != "transfer_refused" || result.Message != "only to ann" {
		t.Fatalf("transfer to bob = %#v; want the check's own denial", result)
	}
}

func TestModelPolicyDeniesWrongModelsAndPanics(t *testing.T) {
	p := For[policyTarget]().
		Ability("view", func(ctxbase.CustomContext, *policyTarget) bool { return true }).
		Ability("boom", func(ctxbase.CustomContext, *policyTarget) bool { panic("boom") })

	// Each is logged, and denies without a message: a denial's message is
	// shown to the user.
	recorder := &policyErrorRecorder{}
	previousLogger, previousEnabled, previousLevel := logger.Log, logger.Enabled(), logger.GetLevel()
	logger.SetLogger(recorder)
	logger.SetEnabled(true)
	logger.SetLevel(config.LogLevelError)
	t.Cleanup(func() {
		logger.SetLogger(previousLogger)
		logger.SetEnabled(previousEnabled)
		logger.SetLevel(previousLevel)
	})
	result, defined := Check(p, "view", newPolicyContext(), "not a target")
	if !defined || result.Allowed || result.Message != "" {
		t.Fatalf("wrong model = %#v, defined %v; want denied", result, defined)
	}
	if logged := strings.Join(recorder.errors, "\n"); !strings.Contains(logged, "policy.policyTarget") {
		t.Fatalf("the wrong model wasn't logged with the type expected: %q", logged)
	}
	if result, defined := Check(p, "view", newPolicyContext()); !defined || result.Allowed || result.Message != "" {
		t.Fatalf("no model = %#v, defined %v; want denied", result, defined)
	}
	result, defined = Check(p, "boom", newPolicyContext(), &policyTarget{})
	if !defined || result.Allowed || result.Message != "" {
		t.Fatalf("panicking check = %#v, defined %v; want denied", result, defined)
	}
	if logged := strings.Join(recorder.errors, "\n"); !strings.Contains(logged, `"boom"`) {
		t.Fatalf("the panicking policy check wasn't logged: %q", logged)
	}

	// A nil model reaches the check, for abilities asked without a record.
	var seenNil bool
	p.Ability("create", func(_ ctxbase.CustomContext, target *policyTarget) bool {
		seenNil = target == nil
		return true
	})
	if result, _ := Check(p, "create", newPolicyContext(), (*policyTarget)(nil)); !result.Allowed || !seenNil {
		t.Fatalf("create with a nil model = %#v, saw nil %v", result, seenNil)
	}
}

// A policy check's panic was only logged, so the app's ErrorReporter never
// heard why its users were refused.
func TestAPolicyCheckThatPanicsIsReported(t *testing.T) {
	previous := apptest.Config()
	t.Cleanup(func() { apptest.SetConfig(previous) })
	apptest.SetConfig(config.New())
	var requests []*http.Request
	var reported []error
	apptest.Config().ErrorReporter = func(r *http.Request, err error) {
		requests, reported = append(requests, r), append(reported, err)
	}
	cause := errors.New("ledger unavailable")
	p := For[policyTarget]().Ability("boom", func(ctxbase.CustomContext, *policyTarget) bool { panic(cause) })

	ctx := newPolicyContext()
	if result, _ := Check(p, "boom", ctx, &policyTarget{}); result.Allowed {
		t.Fatal("a panicking check allowed the ability")
	}
	if len(reported) != 1 || !errors.Is(reported[0], cause) || !strings.Contains(reported[0].Error(), "boom") || requests[0] != ctx.Request {
		t.Fatalf("reported %v with %v, want the check's panic with its request", reported, requests)
	}
}

func TestModelPolicyHooks(t *testing.T) {
	allow := true
	p := For[policyTarget]().
		BeforeFn(func(_ ctxbase.CustomContext, ability string) *bool {
			if ability == "admin" {
				return &allow
			}
			return nil
		}).
		AfterFn(func(_ ctxbase.CustomContext, ability string, _ bool) bool { return ability == "fallback" })

	var withBefore PolicyWithBefore = p
	var withAfter PolicyWithAfter = p
	if got := withBefore.Before(newPolicyContext(), "admin"); got == nil || !*got {
		t.Fatal("Before should decide the admin ability")
	}
	if got := withBefore.Before(newPolicyContext(), "view"); got != nil {
		t.Fatal("Before should carry on for other abilities")
	}
	if !withAfter.After(newPolicyContext(), "fallback", false) || withAfter.After(newPolicyContext(), "view", false) {
		t.Fatal("After should allow only the fallback ability")
	}

	bare := For[policyTarget]()
	if bare.Before(newPolicyContext(), "view") != nil || bare.After(newPolicyContext(), "view", false) {
		t.Fatal("a policy without hooks should carry on, then deny")
	}
}
