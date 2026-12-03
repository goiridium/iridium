package pages_test

import (
	"testing"

	"github.com/goiridium/iridium/bootstrap/resolvers"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/internal/registry"
)

// registeredPagesModel has no page built for it, so only RegisterPageResolvers
// registers its page resolvers.
type registeredPagesModel struct {
	ID uint
}

// RegisterPageResolvers registers every page kind for a model, as it did
// before each page constructor registered its own kind. It was removed, so
// an app that called it no longer compiled.
func TestRegisterPageResolversRegistersEveryPageKind(t *testing.T) {
	pages.RegisterPageResolvers[registeredPagesModel]()

	if _, ok := registry.ResolverFor[*pages.PanelTablePage[registeredPagesModel], *pages.PanelPageInstance, *ctxpanel.PanelPage](resolvers.TablePanelPageResolver); !ok {
		t.Error("the table page resolver isn't registered")
	}
	if _, ok := registry.ResolverFor[*pages.PanelFormPage[registeredPagesModel], *pages.PanelPageInstance, *ctxpanel.PanelPage](resolvers.FormPanelPageResolver); !ok {
		t.Error("the form page resolver isn't registered")
	}
	if _, ok := registry.ResolverFor[*pages.PanelFormRecordPage[registeredPagesModel], *pages.PanelPageInstance, *ctxpanel.PanelPageRecord[registeredPagesModel]](resolvers.RecordFormPanelPageResolver); !ok {
		t.Error("the record page resolver isn't registered")
	}
	if _, ok := registry.ResolverFor[*pages.CustomPanelPage, *pages.PanelPageInstance, *ctxpanel.PanelPage](resolvers.CustomPanelPageResolver); !ok {
		t.Error("the custom page resolver isn't registered")
	}
	if _, ok := registry.ResolverFor[*pages.PanelPageResolvable[*ctxpanel.PanelPageRecord[registeredPagesModel]], *pages.PanelPageConcrete, *ctxpanel.PanelPageRecord[registeredPagesModel]](resolvers.BasePanelPageResolver); !ok {
		t.Error("the record page's chrome resolver isn't registered")
	}
}
