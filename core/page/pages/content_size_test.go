package pages

import (
	"testing"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/internal/apptest"
)

// A page copied the app's DefaultScreenSize when it was built, so one built
// before the app's configuration was applied (a package-level variable, or
// before NewApp) kept the default 8xl. It now reads the configuration when
// it resolves; a page's own size still wins. #82.
func TestPanelPageContentSizeReadsTheConfigurationWhenItResolves(t *testing.T) {
	previous := apptest.Config()
	t.Cleanup(func() { apptest.SetConfig(previous) })
	apptest.SetConfig(config.New())

	built := NewCustomPanelPage("Early", "/early")
	own := NewCustomPanelPage("Own", "/own").ContentSize(enum.PageSizeXl)

	apptest.SetConfig(config.New())
	apptest.Config().DefaultScreenSize = enum.PageSize4Xl

	resolve := func(page *CustomPanelPage) enum.PageSize {
		t.Helper()
		resolved, err := resolveBasePanelPage[*ctxpanel.PanelPage](nil, page.PanelPageResolvable)
		if err != nil {
			t.Fatal(err)
		}
		return resolved.ContentSizeEnum
	}
	if got := resolve(built); got != enum.PageSize4Xl {
		t.Errorf("a page built before the configuration has size %q, want the configured %q", got, enum.PageSize4Xl)
	}
	if got := resolve(own); got != enum.PageSizeXl {
		t.Errorf("a page with its own size has %q, want %q", got, enum.PageSizeXl)
	}

	apptest.Config().DefaultScreenSize = ""
	if got := resolve(built); got != enum.PageSize8Xl {
		t.Errorf("with no configured size a page has %q, want %q", got, enum.PageSize8Xl)
	}
}
