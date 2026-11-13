package actions_test

import (
	stdcontext "context"
	"net/http"
	"net/http/httptest"
	"regexp"
	"strings"
	"testing"

	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxBase"
	"github.com/goiridium/iridium/core/context/ctxPanel"
	"github.com/goiridium/iridium/core/context/ctxTable"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/table/tableactions"
)

func tableActionContext() *ctxTable.Table[urlActionCity] {
	request := httptest.NewRequest(http.MethodGet, "/cities", nil)
	request = request.WithContext(stdcontext.WithValue(request.Context(), ctxkeys.PanelPath, "/admin"))
	return &ctxTable.Table[urlActionCity]{Context: ctxBase.NewContext(request, httptest.NewRecorder())}
}

// An action's Attributes lost to the attributes Iridium sets to run it, while
// a field's win over the live attributes Iridium adds: an app could not send
// a callback's response elsewhere, open a link in a named window, or point a
// table action at another route. The app's attribute replaces Iridium's, also
// when one of them is bound through Alpine, as a table action's route is
// (:hx-post), so the binding can't put Iridium's value back.
func TestAnActionsAttributesWinOverTheOnesThatRunIt(t *testing.T) {
	viewdefaults.RegisterDefaultViews()
	element := regexp.MustCompile(`<(?:a|button)\b[^>]*>`)

	callback := element.FindString(renderAction(t, headerAction("Refresh").
		Callback(func(*ctxPanel.PanelPage) error { return nil }).
		Attributes(map[string]any{"hx-swap": "outerHTML", "hx-target": "#summary"}).
		Resolve(urlActionPage())))
	for _, want := range []string{`hx-swap="outerHTML"`, `hx-target="#summary"`, `hx-post="/admin`} {
		if !strings.Contains(callback, want) {
			t.Errorf("the callback action lacks %s: %s", want, callback)
		}
	}

	link := element.FindString(renderAction(t, headerAction("Report").URL("/admin/report").OpenInNewTab().
		Attributes(map[string]any{"target": "report"}).
		Resolve(urlActionPage())))
	if !strings.Contains(link, `target="report"`) || !strings.Contains(link, `rel="noopener noreferrer"`) {
		t.Errorf("the link should open in the app's window, still without access to this page: %s", link)
	}

	export := element.FindString(renderAction(t, tableactions.NewHeaderActionResolvable[urlActionCity]("Export").
		Callback(func(*ctxTable.Table[urlActionCity]) error { return nil }).
		Attributes(map[string]any{"hx-post": "/admin/exports"}).
		Resolve(tableActionContext())))
	if !strings.Contains(export, `hx-post="/admin/exports"`) || strings.Contains(export, ":hx-post") {
		t.Errorf("the table action should post to the app's route, with no binding to put its own back: %s", export)
	}
}
