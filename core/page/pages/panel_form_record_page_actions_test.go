package pages

import (
	"testing"

	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/context/ctxpanel"
)

type panelFormRecordActionModel struct{}

func TestPanelFormRecordPageHeaderActionsRequireRecordActions(t *testing.T) {
	var headerActions func(
		*PanelFormRecordPage[panelFormRecordActionModel],
		...*actions.ActionResolvable[
			*ctxpanel.PanelPageRecord[panelFormRecordActionModel],
			*ctxpanel.PanelPageRecord[panelFormRecordActionModel],
			panelFormRecordActionModel,
		],
	) *PanelFormRecordPage[panelFormRecordActionModel]

	headerActions = (*PanelFormRecordPage[panelFormRecordActionModel]).HeaderActions
	if headerActions == nil {
		t.Fatal("expected record page HeaderActions method")
	}
}
