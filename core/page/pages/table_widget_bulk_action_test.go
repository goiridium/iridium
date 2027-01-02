package pages

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/form"
	coreTable "github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/tableactions"
	"github.com/goiridium/iridium/core/widget/tablewidget"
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
	bulkAction := tableactions.NewBulkAction[widgetBulkActionModel]("clear").
		Callback(func(*ctxtable.TableBulkAction[widgetBulkActionModel]) error { return nil })
	definition := coreTable.New[widgetBulkActionModel](nil).
		BulkActions(bulkAction)
	page := NewPanelFormPage(
		"headend",
		"/{headend}",
		form.New[widgetBulkActionModel](nil),
	).
		Route("/channeltables/{headend}").
		FooterWidgets(tablewidget.New("channels", definition))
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
	concrete := bulkAction.Resolve(&ctxtable.Table[widgetBulkActionModel]{
		Context: ctxbase.NewContext(request, httptest.NewRecorder()),
	})
	attributes := concrete.GetButtonBlock().AttributesMap
	if attributes[":hx-post"] != "wrapServerQueryString($el.dataset.actionUrl)" {
		t.Fatalf("the bulk action's button does not post the table's state: %q", attributes[":hx-post"])
	}
	gotPost, _ := attributes["data-action-url"].(string)
	wantPost := "/admin/channeltables/0/channels/table/bulk-actions/clear"
	if gotPost != wantPost {
		t.Fatalf("bulk action post route = %q, want %q", gotPost, wantPost)
	}
}
