package ctxbase

import (
	stdcontext "context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/context/ctxkeys"
)

// otherTestUser is a user type the app doesn't use.
type otherTestUser struct{ loginTestUser }

// The signed-in user was read as the app's type with a free function,
// user.As[T](ctx); it is a method on every callback context, as GetAs is.
func TestUserAsReadsTheUserAsTheAppsType(t *testing.T) {
	signedIn := &loginTestUser{id: "7"}
	r := httptest.NewRequest(http.MethodGet, "/", nil)
	r = r.WithContext(stdcontext.WithValue(r.Context(), ctxkeys.User, user.IUser(signedIn)))
	ctx := NewContext(r, httptest.NewRecorder())
	if u, ok := ctx.UserAs[*loginTestUser](); !ok || u != signedIn {
		t.Fatalf("UserAs = %v, %v; want the signed-in user", u, ok)
	}
	if _, ok := ctx.UserAs[*otherTestUser](); ok {
		t.Fatal("UserAs read a user of another type")
	}
}
