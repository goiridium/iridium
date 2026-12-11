package panel_test

import (
	"bytes"
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium-icons/icon/icons"
	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/context/ctxkeys"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/notification/slicestore"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/view/root/app"
)

type priorityUser struct{ id string }

func (u priorityUser) GetID() string                              { return u.id }
func (u priorityUser) GetIdentifier() string                      { return "test" }
func (u priorityUser) GetPasswordHash() string                    { return "" }
func (u priorityUser) GetByID(string) (user.IUser, error)         { return u, nil }
func (u priorityUser) GetByIdentifier(string) (user.IUser, error) { return u, nil }

// The modern sidebar keeps a header action marked Priority, and the
// notification bell, in sight: they are entries above the user menu, and the
// bottom row leaves them out. The top bar still has every action and the
// bell, and the traditional sidebar has no entries.
func TestTheModernSidebarKeepsPriorityControlsInSight(t *testing.T) {
	defaults.RegisterDefaultViews()
	records := []*notification.Record{}
	centre := notification.NewPersistedCentre(slicestore.New(&records, nil), func() *notification.Record {
		return &notification.Record{}
	})
	newPanel := func() *panel.Panel {
		return panel.New(http.NewServeMux()).
			PersistedNotifications(centre).
			HeaderActions(
				panel.NewHeaderAction("about").Ghost().Label("").Icon(icons.Info).Tooltip("About"),
				panel.NewHeaderAction("guide").Ghost().Label("").Icon(icons.BookOpenText).Tooltip("Guide").Priority(),
			)
	}
	render := func(p *panel.Panel) string {
		t.Helper()
		request := httptest.NewRequest(http.MethodGet, "/admin", nil)
		request = request.WithContext(context.WithValue(request.Context(), ctxkeys.User, user.IUser(priorityUser{id: "1"})))
		concrete := p.Resolve(httptest.NewRecorder(), request)
		var out bytes.Buffer
		ctx := context.WithValue(context.Background(), ctxkeys.PanelPath, "/admin")
		if err := app.AppRoot(concrete, templ.NopComponent).Render(ctx, &out); err != nil {
			t.Fatalf("render: %v", err)
		}
		return out.String()
	}
	between := func(html, from, to string) string {
		start := strings.Index(html, from)
		if start < 0 {
			return ""
		}
		end := strings.Index(html[start:], to)
		if end < 0 {
			return ""
		}
		return html[start : start+end]
	}

	html := render(newPanel())
	entries := between(html, "data-sidebar-priority", "<footer")
	row := between(html, "data-sidebar-controls", `x-if="showTopContent"`)
	top := html[strings.Index(html, `x-if="showTopContent"`):]

	if !strings.Contains(entries, `data-sidebar-priority-label="Guide"`) || !strings.Contains(entries, `aria-label="Guide"`) {
		t.Errorf("the Priority action isn't a named entry above the user menu:\n%s", entries)
	}
	if !strings.Contains(entries, "ir-persisted-notifications-entry") {
		t.Errorf("the notification bell isn't an entry above the user menu:\n%s", entries)
	}
	if strings.Contains(entries, "About") {
		t.Error("an action without Priority became an entry")
	}
	if strings.Contains(row, "Guide") || strings.Contains(row, "ir-persisted-notifications-trigger") {
		t.Errorf("the bottom row repeats what is kept in sight:\n%s", row)
	}
	if !strings.Contains(row, "About") {
		t.Error("the bottom row lost the action without Priority")
	}
	if !strings.Contains(top, "Guide") || !strings.Contains(top, "About") || !strings.Contains(top, "ir-persisted-notifications-trigger") {
		t.Error("the top bar lost an action or the bell")
	}

	if strings.Contains(render(newPanel().SidebarStyle(panel.SidebarTraditional)), "data-sidebar-priority") {
		t.Error("the traditional sidebar has entries kept in sight")
	}
}
