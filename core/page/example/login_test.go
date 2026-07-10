package example

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/iridium/id"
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
