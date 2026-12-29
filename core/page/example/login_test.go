package example

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/iridium/id"
)

func TestLoginComponentMountsPanelSSE(t *testing.T) {
	defaults.RegisterDefaultViews()

	login := NewLogin(&form.FormConcrete{
		FEIDable:       id.StaticFEIDable("login-form"),
		ActionRouteStr: "/form/action",
		HideFooterBool: true,
	})

	ctx := context.WithValue(context.Background(), ctxkeys.PanelPath, "/admin")
	var html bytes.Buffer
	if err := login.Component().Render(ctx, &html); err != nil {
		t.Fatalf("render login component: %v", err)
	}

	rendered := html.String()
	if !strings.Contains(rendered, `x-data="global_sse"`) {
		t.Fatal("expected login component to mount the SSE listener")
	}
	if !strings.Contains(rendered, `data-sse-route="&#34;/admin/ir/sse&#34;"`) {
		t.Fatalf("expected login SSE route to target the current panel, got: %s", rendered)
	}
}

// The example login page linked "Reset your password" to
// /admin/reset-password, a page that doesn't exist (in any panel), and its
// unused Form template linked to <panel>/register. Neither link is there.
func TestLoginPageLinksNowhereThatDoesNotExist(t *testing.T) {
	defaults.RegisterDefaultViews()
	login := NewLogin(&form.FormConcrete{FEIDable: id.StaticFEIDable("login-form"), ActionRouteStr: "/form/action"})
	var html bytes.Buffer
	if err := login.Component().Render(context.WithValue(context.Background(), ctxkeys.PanelPath, "/portal"), &html); err != nil {
		t.Fatal(err)
	}
	for _, dead := range []string{"reset-password", "/register"} {
		if strings.Contains(html.String(), dead) {
			t.Errorf("the login page links to %s, which no page serves", dead)
		}
	}
}

// Someone whose session ends is sent to the login page from whatever they
// were doing. It greeted them as it does a new visitor, without a word about
// why.
func TestTheLoginPageSaysThatTheSessionEnded(t *testing.T) {
	defaults.RegisterDefaultViews()
	login := NewLogin(&form.FormConcrete{FEIDable: id.StaticFEIDable("login-form"), ActionRouteStr: "/form/action"})
	for name, c := range map[string]struct {
		ended any
		want  string
	}{
		"the session ended": {true, "Your session ended. Log in to carry on."},
		"signed out":        {false, "Log in to continue to your dashboard"},
		"not known":         {nil, "Log in to continue to your dashboard"},
	} {
		var html bytes.Buffer
		if err := login.Component().Render(context.WithValue(context.Background(), ctxkeys.SessionEnded, c.ended), &html); err != nil {
			t.Fatal(err)
		}
		if subtitle := `<p data-login-subtitle>` + c.want + `</p>`; !strings.Contains(html.String(), subtitle) {
			t.Errorf("%s: the login page doesn't hold %s", name, subtitle)
		}
	}
}
