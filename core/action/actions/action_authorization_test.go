package actions_test

import (
	"github.com/goiridium/iridium/bootstrap/auth"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/context/ctxaction"
	"github.com/goiridium/iridium/network/wrapper"
)

func TestActionCanAuthorizesEveryRequestBeforeTheCallback(t *testing.T) {
	allowed := false
	called := false
	action := actions.NewAction[*ctxaction.Action, any]("secured-action", resolvers.BaseActionResolver, "").
		Authorize(auth.AllowWhen(func(*ctxaction.Action) bool {
			return allowed
		})).
		Callback(func(*ctxaction.Action) error {
			called = true
			return nil
		})

	mux := http.NewServeMux()
	action.GetActionable().Execute(wrapper.NewGeneralMux(mux))

	deniedResponse := httptest.NewRecorder()
	mux.ServeHTTP(deniedResponse, httptest.NewRequest(http.MethodPost, "/secured-action", nil))
	if deniedResponse.Code != http.StatusForbidden {
		t.Fatalf("expected denied action response %d, got %d", http.StatusForbidden, deniedResponse.Code)
	}
	if called {
		t.Fatal("action callback ran after authorization was denied")
	}

	allowed = true
	allowedResponse := httptest.NewRecorder()
	mux.ServeHTTP(allowedResponse, httptest.NewRequest(http.MethodPost, "/secured-action", nil))
	if allowedResponse.Code != http.StatusOK {
		t.Fatalf("expected authorized action response %d, got %d", http.StatusOK, allowedResponse.Code)
	}
	if !called {
		t.Fatal("authorized action callback did not run")
	}
}

func TestActionCanRejectsANilCallback(t *testing.T) {
	action := actions.NewAction[*ctxaction.Action, any]("secured-action", resolvers.BaseActionResolver, "")
	defer func() {
		if recover() == nil {
			t.Fatal("expected nil action authorization callback to panic")
		}
	}()
	action.Authorize(auth.AllowWhen(nil))
}

func TestActionCallbackRegistersSlugifiedDisplayName(t *testing.T) {
	called := false
	action := actions.NewAction[*ctxaction.Action, any](
		"Reset To Defaults",
		resolvers.BaseActionResolver,
		"/file-settings/header-actions/",
	).Callback(func(*ctxaction.Action) error {
		called = true
		return nil
	})

	mux := http.NewServeMux()
	action.GetActionable().Execute(wrapper.NewGeneralMux(mux))

	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(
		http.MethodPost,
		"/file-settings/header-actions/reset-to-defaults",
		nil,
	))

	if response.Code != http.StatusOK {
		t.Fatalf("expected slugified action response %d, got %d", http.StatusOK, response.Code)
	}
	if !called {
		t.Fatal("slugified action route did not run its callback")
	}
	if action.GetName() != "Reset To Defaults" {
		t.Fatalf("expected display name to remain unchanged, got %q", action.GetName())
	}
}
