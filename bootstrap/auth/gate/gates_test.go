package gate

import (
	stdcontext "context"
	"errors"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/sessions"
	"github.com/iridiumgo/iridium/bootstrap/auth"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/auth/user"
	"github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
)

type gateTestUser struct{ ID uint }

func (u *gateTestUser) GetID() uint             { return u.ID }
func (u *gateTestUser) GetIdentifier() string   { return "" }
func (u *gateTestUser) GetPasswordHash() string { return "" }
func (u *gateTestUser) GetByID(uint) (user.IUser, error) {
	return nil, errors.New("not found")
}
func (u *gateTestUser) GetByIdentifier(string) (user.IUser, error) {
	return nil, errors.New("not found")
}

// A typed gate evaluated for a request with no authenticated user used to hit
// logger.Assert ("User type mismatch"), which panics outside production; it
// must simply deny. DefineSimpleTypedGate was built on DefineTypedGate and so
// asserted "Target not provided" whenever it was checked, as intended, with
// no target.
func TestTypedGatesDenyAnonymousUsersAndSimpleGatesNeedNoTarget(t *testing.T) {
	previousAsserts, previousStore, previousFactory := config.Config.EnableInternalAsserts, auth.Store, user.UserFactory
	config.Config.EnableInternalAsserts = true
	auth.Store = sessions.NewCookieStore([]byte("0123456789abcdef0123456789abcdef"))
	user.RegisterType[*gateTestUser]()
	t.Cleanup(func() {
		config.Config.EnableInternalAsserts, auth.Store, user.UserFactory = previousAsserts, previousStore, previousFactory
		gatesMu.Lock()
		delete(gates, "gate-test-edit")
		delete(gates, "gate-test-admin")
		gatesMu.Unlock()
	})

	DefineTypedGate("gate-test-edit", func(_ context.CustomContext, u *gateTestUser, target string) bool {
		return u.ID == 7 && target == "record"
	})
	DefineSimpleTypedGate("gate-test-admin", func(_ context.CustomContext, u *gateTestUser) bool {
		return u.ID == 7
	})

	anonymous := context.NewContext(httptest.NewRequest("GET", "/", nil), httptest.NewRecorder())
	if Can(&anonymous, "gate-test-edit", "record") || Can(&anonymous, "gate-test-admin") {
		t.Fatal("an anonymous request must be denied")
	}

	request := httptest.NewRequest("GET", "/", nil)
	request = request.WithContext(stdcontext.WithValue(request.Context(), ctxkeys.User, &gateTestUser{ID: 7}))
	signedIn := context.NewContext(request, httptest.NewRecorder())
	if !Can(&signedIn, "gate-test-edit", "record") {
		t.Fatal("typed gate should allow the matching user")
	}
	if !Can(&signedIn, "gate-test-admin") {
		t.Fatal("simple typed gate should allow the matching user without a target")
	}
}
