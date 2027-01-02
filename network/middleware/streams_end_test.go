package middleware

import (
	"bufio"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/internal/testauth"
	"github.com/goiridium/iridium/network/routes"
	"github.com/goiridium/iridium/network/sse"
)

// csrfTiers are where a panel can list CSRF. In Middleware it runs for the
// event stream's own request, as for any other; in PanelMiddleware only in
// the check a stream opens with, whose cookies don't reach the browser.
var csrfTiers = map[string]func(*panel.Panel){
	"Middleware":      func(p *panel.Panel) { p.Middleware(CSRF) },
	"PanelMiddleware": func(p *panel.Panel) { p.PanelMiddleware(CSRF) },
}

// streamPanel serves a panel for ada and grace with a page, a sign-in page
// and its event stream.
func streamPanel(t *testing.T, useCSRF func(*panel.Panel)) (*httptest.Server, *sse.Broker, *browser) {
	t.Helper()
	previousConfig := apptest.Config()
	t.Cleanup(func() { apptest.SetConfig(previousConfig) })
	apptest.SetConfig(apptest.Keyed(config.New()))
	testauth.Use(t, &account{id: "ada"}, &account{id: "grace"})
	viewdefaults.RegisterDefaultViews()

	mux := http.NewServeMux()
	p := panel.New(mux).ID("admin").Path("admin").
		AuthMiddleware(RequireUserAccount).
		PanelItems(
			pages.NewCustomPanelPage("Orders", "/orders"),
			pages.NewCustomPanelPage("Sign in", "/login").SkipAuth(),
		)
	useCSRF(p)
	p.RegisterRoutes()
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)
	// Before the server closes, which waits for the streams to end.
	t.Cleanup(p.SSEBroker.Close)
	return server, p.SSEBroker, newBrowser(t)
}

// stream is an open tab's event stream.
type stream struct {
	events chan string
	ended  chan struct{}
}

// openStream opens a tab's stream with the browser's cookies.
func (b *browser) openStream(server *httptest.Server) *stream {
	b.t.Helper()
	request, err := http.NewRequest(http.MethodGet, server.URL+"/admin"+routes.SSERoute, nil)
	if err != nil {
		b.t.Fatal(err)
	}
	for _, c := range b.cookies {
		request.AddCookie(c)
	}
	response, err := server.Client().Do(request)
	if err != nil {
		b.t.Fatal(err)
	}
	b.t.Cleanup(func() { _ = response.Body.Close() })
	for _, c := range response.Cookies() {
		b.cookies[c.Name] = c
	}
	s := &stream{events: make(chan string, 200), ended: make(chan struct{})}
	go func() {
		defer close(s.ended)
		for lines := bufio.NewScanner(response.Body); lines.Scan(); {
			if event, ok := strings.CutPrefix(lines.Text(), "data: "); ok {
				s.events <- event
			}
		}
	}()
	return s
}

// receives reports whether a message sent to the user reaches the stream. It
// sends until one does: a stream joins the broker just after it opens.
func (s *stream) receives(broker *sse.Broker, userID string) bool {
	for range 50 {
		broker.SendToUser(userID, "for-"+userID, nil)
		select {
		case event := <-s.events:
			if strings.Contains(event, "for-"+userID) {
				return true
			}
		case <-time.After(10 * time.Millisecond):
		}
	}
	return false
}

func (s *stream) hasEnded() bool {
	select {
	case <-s.ended:
		return true
	default:
		return false
	}
}

// endsWithin reports whether the stream asks its page to reconnect, and ends.
func (s *stream) endsWithin(wait time.Duration) bool {
	select {
	case <-s.ended:
	case <-time.After(wait):
		return false
	}
	last := ""
	for len(s.events) > 0 {
		last = <-s.events
	}
	return strings.Contains(last, sse.ReconnectEvent)
}

// A tab left open after its user signed out in another went on receiving what
// was sent to that user, also once someone else had signed in. Its stream
// ends with the browser's next request, and the page's new one is a guest's,
// then the next user's.
func TestSigningOutEndsTheStreamsOfTheBrowsersOtherTabs(t *testing.T) {
	for tier, useCSRF := range csrfTiers {
		t.Run(tier, func(t *testing.T) {
			server, broker, b := streamPanel(t, useCSRF)
			session := apptest.Config().SessionCookieName()

			b.cookies[session] = testauth.SessionCookie(t, &account{id: "ada"})
			b.visit(server.Config.Handler, http.MethodGet, "/admin/orders")
			tab := b.openStream(server)
			if !tab.receives(broker, "ada") {
				t.Fatal("ada's stream doesn't receive ada's messages")
			}

			delete(b.cookies, session)
			b.visit(server.Config.Handler, http.MethodGet, "/admin/login")
			if !tab.endsWithin(streamsEndAfter + time.Second) {
				t.Fatal("the stream outlived ada's signing out")
			}
			tab = b.openStream(server)
			if tab.receives(broker, "ada") {
				t.Error("a signed-out browser's stream receives ada's messages")
			}

			b.cookies[session] = testauth.SessionCookie(t, &account{id: "grace"})
			b.visit(server.Config.Handler, http.MethodGet, "/admin/orders")
			if !tab.endsWithin(streamsEndAfter + time.Second) {
				t.Fatal("the guest's stream stayed open once grace signed in")
			}
			if tab = b.openStream(server); !tab.receives(broker, "grace") {
				t.Error("grace's stream doesn't receive grace's messages")
			}
		})
	}
}

// The streams that open before a page has loaded for the browser's new user
// leave one another open: they would end each other, and their pages
// reconnect without end. The last user's stream ends with the first request
// that gives the browser its new cookies: a stream's own where CSRF runs for
// it, else the page that loads next, which ends every stream opened before it.
func TestOpeningAStreamLeavesTheUsersOtherStreamsOpen(t *testing.T) {
	for tier, useCSRF := range csrfTiers {
		t.Run(tier, func(t *testing.T) {
			server, broker, b := streamPanel(t, useCSRF)
			session := apptest.Config().SessionCookieName()
			b.cookies[session] = testauth.SessionCookie(t, &account{id: "ada"})
			b.visit(server.Config.Handler, http.MethodGet, "/admin/orders")
			adas := b.openStream(server)

			b.cookies[session] = testauth.SessionCookie(t, &account{id: "grace"})
			first := b.openStream(server)
			if !first.receives(broker, "grace") {
				t.Fatal("grace's stream doesn't receive grace's messages")
			}
			second := b.openStream(server)
			time.Sleep(streamsEndAfter + 200*time.Millisecond)
			if first.hasEnded() {
				t.Error("opening a second stream ended the first")
			}
			if ended, byStream := adas.hasEnded(), tier == "Middleware"; ended != byStream {
				t.Errorf("ada's stream ended as grace's opened: %t, want %t", ended, byStream)
			}

			b.visit(server.Config.Handler, http.MethodGet, "/admin/orders")
			if !adas.endsWithin(streamsEndAfter + time.Second) {
				t.Error("ada's stream stayed open once a page had loaded for grace")
			}
			for name, s := range map[string]*stream{"first": first, "second": second} {
				if tier == "PanelMiddleware" {
					if !s.endsWithin(time.Second) {
						t.Errorf("grace's %s stream, opened with ada's cookies, stayed open", name)
					}
					s = b.openStream(server)
				}
				if !s.receives(broker, "grace") {
					t.Errorf("grace's %s stream, or the one its page opens next, doesn't receive grace's messages", name)
				}
			}
		})
	}
}

// Signing in again as the same user leaves that user's streams open, but each
// ends with the session it was opened with: the checks it runs to keep the
// stream don't renew that session, as a request of the user's would.
func TestAStreamEndsWithTheSessionItWasOpenedWith(t *testing.T) {
	for tier, useCSRF := range csrfTiers {
		t.Run(tier, func(t *testing.T) {
			server, broker, b := streamPanel(t, useCSRF)
			apptest.Config().Streams.Recheck = 20 * time.Millisecond
			session := apptest.Config().SessionCookieName()
			b.cookies[session] = testauth.SessionCookie(t, &account{id: "ada"})
			b.visit(server.Config.Handler, http.MethodGet, "/admin/orders")

			// Ada has worked nearly to the end of a session that a request of
			// hers would renew.
			now := time.Now().Unix()
			end := now + 3
			b.cookies[session] = testauth.Cookie(t, map[any]any{"user_id": "ada", "created_at": now, "expires_at": end})
			tab := b.openStream(server)

			b.cookies[session] = testauth.SessionCookie(t, &account{id: "ada"})
			b.visit(server.Config.Handler, http.MethodGet, "/admin/orders")
			if !tab.receives(broker, "ada") {
				t.Fatal("ada's stream ended when ada signed in again")
			}
			if !tab.endsWithin(time.Until(time.Unix(end, 0)) + time.Second) {
				t.Fatal("the stream outlived the session it was opened with")
			}
			if time.Now().Unix() < end {
				t.Error("the stream ended before its session did")
			}
			if tab = b.openStream(server); !tab.receives(broker, "ada") {
				t.Error("the page's next stream doesn't receive ada's messages")
			}
		})
	}
}
