package bootstrap

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/a-h/templ"

	"github.com/iridiumgo/iridium/config"
)

type registryProbe struct{}

// With internal asserts off (the production setting) a bad registration only
// logs. It was stored anyway, so the mistake surfaced later as a panic on
// every render that used the view: Render on a nil static view, or a call
// through a nil view func.
func TestBadViewRegistrationsAreNotStoredWhenAssertsAreOff(t *testing.T) {
	previous := config.Config.EnableInternalAsserts
	config.Config.EnableInternalAsserts = false
	t.Cleanup(func() { config.Config.EnableInternalAsserts = previous })

	RegisterStaticView("audit-nil-static-view", nil)
	RegisterNamedView[*registryProbe]("audit-nil-view-fn", nil)

	var out bytes.Buffer
	func() {
		defer func() {
			if r := recover(); r != nil {
				t.Fatalf("rendering a rejected view registration panicked: %v", r)
			}
		}()
		for _, component := range []templ.Component{
			MustResolveStaticView("audit-nil-static-view"),
			MustResolveTypedView("audit-nil-view-fn", &registryProbe{}),
		} {
			if err := component.Render(context.Background(), &out); err != nil {
				t.Fatalf("render: %v", err)
			}
		}
	}()
	if got := strings.Count(out.String(), "error rendering this component"); got != 2 {
		t.Fatalf("expected the inline rendering error for both views, got %q", out.String())
	}
}
