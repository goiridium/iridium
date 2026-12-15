package actions_test

import (
	"github.com/goiridium/iridium/bootstrap/auth"
	"net/http"
	"net/url"
	"testing"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/context/ctxaction"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
)

type baseAction = actions.ActionResolvable[*ctxaction.Action, *ctxaction.Action, any]

func refuseAll(*ctxaction.Action) bool { return false }

// A copy's routes answer to the copy: a Authorize, Hidden or Disabled added to the
// copy refuses its callback, and the original keeps its own.
func TestCopiedActionRoutesAnswerToTheCopy(t *testing.T) {
	called := 0
	original := actions.NewAction[*ctxaction.Action, any]("refund", resolvers.BaseActionResolver, "").
		Callback(func(*ctxaction.Action) error {
			called++
			return nil
		})

	tightened := []func(*baseAction){
		func(a *baseAction) { a.Authorize(auth.AllowWhen(refuseAll)) },
		func(a *baseAction) { a.Hidden() },
		func(a *baseAction) { a.Disabled() },
	}
	for i, tighten := range tightened {
		copied := original.Copy().(*baseAction)
		tighten(copied)
		called = 0
		if response := serve(serveActionRoutes(copied.GetActionable()), http.MethodPost, "/refund", nil); response.Code != http.StatusForbidden || called != 0 {
			t.Errorf("copy %d refuses: status %d, callback ran %d time(s); want 403 and none", i, response.Code, called)
		}
	}

	called = 0
	if response := serve(serveActionRoutes(original.GetActionable()), http.MethodPost, "/refund", nil); response.Code != http.StatusOK || called != 1 {
		t.Fatalf("original after copies were tightened: status %d, callback ran %d time(s); want 200 and once", response.Code, called)
	}

	// A copy replacing its callback leaves the original's alone.
	copied := original.Copy().(*baseAction)
	copiedRan := false
	copied.Callback(func(*ctxaction.Action) error {
		copiedRan = true
		return nil
	})
	called = 0
	serve(serveActionRoutes(copied.GetActionable()), http.MethodPost, "/refund", nil)
	serve(serveActionRoutes(original.GetActionable()), http.MethodPost, "/refund", nil)
	if !copiedRan || called != 1 {
		t.Fatalf("copy's own callback ran %v, original's ran %d time(s); want true and once", copiedRan, called)
	}
}

// A copied action's modal form routes answer to the copy's Authorize.
func TestCopiedActionModalFormAnswersToTheCopy(t *testing.T) {
	viewdefaults.RegisterDefaultViews()
	definition := form.New[ModalFormUser](nil).
		ID("refund").
		Schema(fields.NewInput[ModalFormUser]("Name")).
		Action(func(*ctxform.FormSubmit[ModalFormUser]) error { return nil })
	original := actions.NewAction[*ctxaction.Action, any]("refund", resolvers.BaseActionResolver, "").
		ModalForm(definition)

	copied := original.Copy().(*baseAction)
	copied.Authorize(auth.AllowWhen(refuseAll))
	if response := serve(serveActionRoutes(copied.GetActionable()), http.MethodGet, "/refund/modal/form", url.Values{}); response.Code != http.StatusForbidden {
		t.Errorf("copy's modal form while its Authorize refuses: status %d, want 403", response.Code)
	}
	if response := serve(serveActionRoutes(original.GetActionable()), http.MethodGet, "/refund/modal/form", nil); response.Code != http.StatusOK {
		t.Errorf("original's modal form: status %d, want 200", response.Code)
	}
}

// A copied submenu trigger owns copies of its items: they answer to the
// copy's Authorize, and tightening a copied item leaves the original's alone.
func TestCopiedSubmenuItemsAnswerToTheCopiedTrigger(t *testing.T) {
	ran := 0
	original := panelMenuItem("danger").Submenu(
		panelMenuItem("delete").Callback(func(*ctxpanel.PanelMenu) error {
			ran++
			return nil
		}),
	)
	const itemRoute = "/menu-actions/danger/menu-actions/delete"

	copied := original.Copy()
	copied.Authorize(auth.AllowWhen(func(*ctxpanel.PanelMenu) bool { return false }))
	ran = 0
	if response := serve(serveActionRoutes(copied.GetActionable()), http.MethodPost, itemRoute, nil); response.Code != http.StatusForbidden || ran != 0 {
		t.Errorf("item of a copied trigger whose Authorize refuses: status %d, ran %d time(s); want 403 and none", response.Code, ran)
	}

	copied = original.Copy()
	copied.Children[0].Authorize(auth.AllowWhen(func(*ctxpanel.PanelMenu) bool { return false }))
	ran = 0
	if response := serve(serveActionRoutes(copied.GetActionable()), http.MethodPost, itemRoute, nil); response.Code != http.StatusForbidden || ran != 0 {
		t.Errorf("copied item whose Authorize refuses: status %d, ran %d time(s); want 403 and none", response.Code, ran)
	}

	ran = 0
	if response := serve(serveActionRoutes(original.GetActionable()), http.MethodPost, itemRoute, nil); response.Code != http.StatusOK || ran != 1 {
		t.Fatalf("original after its copies were tightened: status %d, ran %d time(s); want 200 and once", response.Code, ran)
	}
	if original.Children[0] == copied.Children[0] {
		t.Fatal("copied trigger shares its items with the original")
	}
}
