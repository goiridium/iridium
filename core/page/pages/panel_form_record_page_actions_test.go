package pages

import (
	"testing"

	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/context/ctxPanel"
)

type panelFormRecordActionModel struct{}

func TestPanelFormRecordPageHeaderActionsRequireRecordActions(t *testing.T) {
	var headerActions func(
		*PanelFormRecordPage[panelFormRecordActionModel],
		...*actions.ActionResolvable[
			*ctxPanel.PanelPageRecord[panelFormRecordActionModel],
			*ctxPanel.PanelPageRecord[panelFormRecordActionModel],
			panelFormRecordActionModel,
		],
	) *PanelFormRecordPage[panelFormRecordActionModel]

	headerActions = (*PanelFormRecordPage[panelFormRecordActionModel]).HeaderActions
	if headerActions == nil {
		t.Fatal("expected record page HeaderActions method")
	}
}
