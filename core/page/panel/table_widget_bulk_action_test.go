package panel

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	coreContext "github.com/iridiumgo/iridium/core/context"
	"github.com/iridiumgo/iridium/core/context/ctxTable"
	"github.com/iridiumgo/iridium/core/context/ctxkeys"
	"github.com/iridiumgo/iridium/core/form"
	coreTable "github.com/iridiumgo/iridium/core/table"
	tableAction "github.com/iridiumgo/iridium/core/table/action"
	tableWidget "github.com/iridiumgo/iridium/core/widget/table"
)

type widgetBulkActionModel struct {
	ID string
}

func (m widgetBulkActionModel) GetID() string {
	return m.ID
}

func (m *widgetBulkActionModel) SetID(id string) {
	m.ID = id
}

func TestFooterTableWidgetBulkActionUsesComposedPageRoute(t *testing.T) {
	bulkAction := tableAction.NewBulkActionResolvable[widgetBulkActionModel]("clear", nil).
		Callback(func(*ctxTable.TableBulkAction[widgetBulkActionModel]) error { return nil })
	definition := coreTable.NewTable[widgetBulkActionModel](nil).
		BulkActions(bulkAction)
	page := NewPanelFormPage(
		"headend",
		"/{headend}",
		form.NewForm[widgetBulkActionModel](nil),
	).
		Route("/channeltables/{headend}").
		FooterWidgets(tableWidget.NewResolvableTableWidget("channels", definition))
	page.CompileRoute("")

	mux := &recordingMux{}
	page.RegisterRoutes(mux)

	wantPattern := "POST /channeltables/{headend}/channels/table/bulk-actions/clear"
	assertRegisteredRoute(t, mux.patterns, wantPattern)
	for _, pattern := range mux.patterns {
		if strings.Contains(pattern, "/bulk-actions/table/bulk-actions/") {
			t.Fatalf("bulk action route contains a duplicate prefix: %q", pattern)
		}
	}

	request := httptest.NewRequest(http.MethodGet, "/channeltables/0", nil)
	request.SetPathValue("headend", "0")
	request = request.WithContext(context.WithValue(request.Context(), ctxkeys.PanelPath, "/admin"))
	concrete := bulkAction.Resolve(&ctxTable.Table[widgetBulkActionModel]{
		Context: coreContext.NewContext(request, httptest.NewRecorder()),
	})
	gotPost, _ := concrete.GetButtonBlock().AttributesMap[":hx-post"].(string)
	wantPost := `wrapServerQueryString("/admin/channeltables/0/channels/table/bulk-actions/clear")`
	if gotPost != wantPost {
		t.Fatalf("bulk action post route = %q, want %q", gotPost, wantPost)
	}
}
