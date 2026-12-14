package layout_test

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout/tabs"
)

// Hidden tabs (Hidden/HiddenFn/VisibleFn) still rendered their tab button, and
// clicking it showed an empty panel; a hidden default tab opened that way.
func TestHiddenTabsRenderNoTabButton(t *testing.T) {
	secret := tabs.NewTab[renderIsolationModel]("SecretTab").
		HiddenFn(func(*ctxform.Field[renderIsolationModel]) (bool, error) { return true, nil }).
		Schema(fields.NewInput[renderIsolationModel]("Secret"))
	container := tabs.NewTabContainer[renderIsolationModel]("Tabs").
		DefaultTab(secret.IDStr).
		Schema(
			tabs.NewTab[renderIsolationModel]("GeneralTab").
				Schema(fields.NewInput[renderIsolationModel]("General")),
			secret,
		)

	var resolved *tabs.TabContainerConcrete
	for _, f := range loadForm(t, container) {
		if c, ok := f.(*tabs.TabContainerConcrete); ok {
			resolved = c
		}
	}
	if resolved == nil {
		t.Fatal("tab container did not resolve")
	}
	var html bytes.Buffer
	if err := resolved.Component().Render(context.Background(), &html); err != nil {
		t.Fatal(err)
	}
	out := html.String()
	if !strings.Contains(out, "GeneralTab") {
		t.Fatalf("visible tab missing from render:\n%s", out)
	}
	if strings.Contains(out, "SecretTab") || strings.Contains(out, secret.IDStr) {
		t.Fatalf("hidden tab rendered a tab button or panel:\n%s", out)
	}
	if strings.Contains(out, `data-default-tab="&#34;`+secret.IDStr) {
		t.Fatalf("hidden tab chosen as the default:\n%s", out)
	}
}
