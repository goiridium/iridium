package context

import (
	"encoding/json"
	"net/http/httptest"
	"testing"

	"github.com/gorilla/sessions"
	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/user"
)

// Saved table search and filters live in the browser, keyed by the table, and
// only signing out cleared them, so the next account to sign in on the
// browser got the previous one's. Signing in now clears them too.
func TestLoginClearsTheBrowsersSavedTableState(t *testing.T) {
	previousConfig, previousStore, previousUserFactory := config.Config, auth.Store, user.UserFactory
	t.Cleanup(func() { config.Config, auth.Store, user.UserFactory = previousConfig, previousStore, previousUserFactory })

	passwordHash, err := HashPassword("correct horse battery staple")
	if err != nil {
		t.Fatal(err)
	}
	account := &loginTestUser{id: 42, identifier: "user@example.com", passwordHash: passwordHash}
	user.UserFactory = func() user.IUser { return account }
	config.Config = config.NewIridiumConfig()
	config.Config.AppEnv = config.EnvTest
	auth.Store = sessions.NewCookieStore([]byte("0123456789abcdef0123456789abcdef"))

	for name, tc := range map[string]struct {
		password string
		clears   bool
	}{
		"a successful sign-in": {password: "correct horse battery staple", clears: true},
		"a failed sign-in":     {password: "wrong", clears: false},
	} {
		t.Run(name, func(t *testing.T) {
			request := httptest.NewRequest("POST", "http://localhost/admin/login", nil)
			request.Header.Set("HX-Request", "true")
			response := httptest.NewRecorder()
			ctx := NewContext(request, response)
			_, _ = ctx.LoginUser(account.identifier, tc.password)

			triggers := map[string]any{}
			if header := response.Header().Get("HX-Trigger"); header != "" {
				if err := json.Unmarshal([]byte(header), &triggers); err != nil {
					t.Fatal(err)
				}
			}
			if _, clears := triggers["ClearHTMXSession"]; clears != tc.clears {
				t.Fatalf("HX-Trigger %q; want ClearHTMXSession %v", response.Header().Get("HX-Trigger"), tc.clears)
			}
		})
	}
}
