package example

import (
	"context"
	"testing"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/auth/sessionguard"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/context/ctxbase"
)

// oneAccountHash is the password hash of oneAccount's only account.
var oneAccountHash string

// oneAccount is the app's one account: ada@example.com, ID 1.
type oneAccount struct{}

func (oneAccount) GetID() string           { return "1" }
func (oneAccount) GetPasswordHash() string { return oneAccountHash }

// oneAccountUsers finds oneAccount.
type oneAccountUsers struct{}

func (oneAccountUsers) FindByID(_ context.Context, id string) (user.IUser, error) {
	if id == "1" {
		return oneAccount{}, nil
	}
	return nil, nil
}

func (oneAccountUsers) FindByIdentifier(_ context.Context, identifier string) (user.IUser, error) {
	if identifier == "ada@example.com" {
		return oneAccount{}, nil
	}
	return nil, nil
}

// Signing in on the login page returns to the page RequireUserAccount sent
// the guest from, named in the login page's ?return=, if it is in the panel.
func TestLoginPageReturnsToTheGuestsPage(t *testing.T) {
	h := newLoginHarness(t, "admin", config.LoginThrottle{})
	config.Config.Guard = sessionguard.New(oneAccountUsers{})
	hash, err := ctxbase.HashPassword("correct horse")
	if err != nil {
		t.Fatal(err)
	}
	oneAccountHash = hash

	cases := map[string]string{
		"/admin/login?return=%2Fadmin%2Forders%3Fpage%3D2": "/admin/orders?page=2",
		"/admin/login?return=https%3A%2F%2Fevil.example":   "/admin",
		"/admin/login?return=%2Felsewhere":                 "/admin",
		"/admin/login":                                     "/admin",
	}
	for page, want := range cases {
		const client = "203.0.113.9:4100"
		request := h.submission(client, "ada@example.com", "correct horse")
		// htmx sends the page the form is on.
		request.Header.Set("HX-Current-Url", "http://example.com"+page)
		response := h.serve(request, client)
		if got := response.Header().Get("HX-Redirect"); got != want {
			t.Errorf("signed in on %s: HX-Redirect %q (status %d), want %q", page, got, response.Code, want)
		}
	}
}
