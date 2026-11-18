package ctxBase

import (
	"errors"
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/core/auth/user"
)

// nilLookupUser finds no account without saying so: its lookup returns a nil
// *loginTestUser and no error, as a Find that matched nothing does.
type nilLookupUser struct{ loginTestUser }

func (u *nilLookupUser) GetByIdentifier(string) (user.IUser, error) {
	var none *loginTestUser
	return none, nil
}

// Signing in with no registered user type called the nil user factory, and a
// lookup returning a typed nil passed the nil check and was dereferenced:
// both panicked instead of refusing the sign-in.
func TestSignInWithoutAUserRefusesInsteadOfPanicking(t *testing.T) {
	signIn := func() (err error) {
		defer func() {
			if recovered := recover(); recovered != nil {
				err = fmt.Errorf("panicked: %v", recovered)
			}
		}()
		ctx := NewContext(httptest.NewRequest("POST", "http://localhost/admin/login", nil), httptest.NewRecorder())
		_, err = ctx.LoginUser("ada@example.com", "secret")
		return err
	}

	useLoginUser(t, &nilLookupUser{}, "development")
	if err := signIn(); !errors.Is(err, ErrInvalidCredentials) {
		t.Fatalf("a lookup returning a nil user: %v, want ErrInvalidCredentials", err)
	}

	user.UserFactory = nil
	if err := signIn(); !errors.Is(err, user.ErrNoUserType) {
		t.Fatalf("no registered user type: %v, want ErrNoUserType", err)
	}
}
