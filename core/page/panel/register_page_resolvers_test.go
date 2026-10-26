package panel_test

import (
	"testing"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	"github.com/iridiumgo/iridium/core/context/ctxPanel"
	"github.com/iridiumgo/iridium/core/page/panel"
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
	panel.RegisterPageResolvers[registeredPagesModel]()

	if _, ok := bootstrap.ResolverFor[*panel.PanelTablePage[registeredPagesModel], *panel.PanelPageInstance, *ctxPanel.PanelPage](resolvers.TablePanelPageResolver); !ok {
		t.Error("the table page resolver isn't registered")
	}
	if _, ok := bootstrap.ResolverFor[*panel.PanelFormPage[registeredPagesModel], *panel.PanelPageInstance, *ctxPanel.PanelPage](resolvers.FormPanelPageResolver); !ok {
		t.Error("the form page resolver isn't registered")
	}
	if _, ok := bootstrap.ResolverFor[*panel.PanelFormRecordPage[registeredPagesModel], *panel.PanelPageInstance, *ctxPanel.PanelPageRecord[registeredPagesModel]](resolvers.RecordFormPanelPageResolver); !ok {
		t.Error("the record page resolver isn't registered")
	}
	if _, ok := bootstrap.ResolverFor[*panel.CustomPanelPage, *panel.PanelPageInstance, *ctxPanel.PanelPage](resolvers.CustomPanelPageResolver); !ok {
		t.Error("the custom page resolver isn't registered")
	}
	if _, ok := bootstrap.ResolverFor[*panel.PanelPageResolvable[*ctxPanel.PanelPageRecord[registeredPagesModel]], *panel.PanelPageConcrete, *ctxPanel.PanelPageRecord[registeredPagesModel]](resolvers.BasePanelPageResolver); !ok {
		t.Error("the record page's chrome resolver isn't registered")
	}
}
