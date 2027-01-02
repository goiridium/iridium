package route_access_test

import (
	"bufio"
	"cmp"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/goiridium/iridium/network/sse"
)

// The panel's own routes that answer each user differently, rather than let
// them in or refuse them.

// nothingElse asks for an address in the panel that none of its routes has,
// which is all the panel's mount answers itself.
func nothingElse(t *testing.T, s *site) {
	s.everyWay("/admin/{path...}", "/admin/nowhere", func(a ask, st style) {
		for _, who := range []asker{guest, removed, signedInUser} {
			got := s.send(prepared{ask: a, style: st}, who)
			if got.status != http.StatusNotFound || len(got.did) > 0 {
				t.Errorf("%s %s (%s) as %s: wants a 404\n%s", a.method, a.url, st.name, who.name, got)
			}
			s.noLeak(t, a, st, who, nil, got)
		}
	})
}

// opensTheFirstPage asks for the panel's root, which leads to the first page
// of the sidebar that the user may open.
func opensTheFirstPage(at string) func(*testing.T, *site) {
	return func(t *testing.T, s *site) {
		s.everyWay(at, at, func(a ask, st style) {
			if a.method != http.MethodGet && a.method != http.MethodHead {
				for _, who := range []asker{guest, removed, signedInUser} {
					if got := s.send(prepared{ask: a, style: st}, who); got.status != http.StatusMethodNotAllowed || len(got.did) > 0 {
						t.Errorf("%s %s (%s) as %s: wants a 405\n%s", a.method, a.url, st.name, who.name, got)
					}
				}
				return
			}
			s.keepsOut(t, a, st)
			// Each page it leads to refuses them the next time, until there is
			// none left.
			var barred, opened []string
			for {
				got := s.send(prepared{ask: a, style: st}, signedInUser, barred...)
				s.noLeak(t, a, st, signedInUser, barred, got)
				if got.status == http.StatusNotFound {
					break
				}
				address := leadsTo(got)
				page := pageAt(address)
				if page == nil || !page.mayBeReadBy(signedInUser, barred) || slices.Contains(opened, page.place) {
					t.Errorf("%s %s (%s) leads a user refused by %q to %q, which isn't a page they may open\n%s", a.method, a.url, st.name, barred, address, got)
					return
				}
				barred, opened = append(barred, page.place), append(opened, page.place)
			}
			if !slices.Contains(opened, "report list") || !slices.Contains(opened, "invoices") {
				t.Errorf("%s %s (%s) led only to %q", a.method, a.url, st.name, opened)
			}
		})
	}
}

// leadsTo is the address that an answer sends the browser to.
func leadsTo(got answer) string {
	var inPanel struct{ Path string }
	_ = json.Unmarshal([]byte(got.header.Get("HX-Location")), &inPanel)
	return cmp.Or(got.header.Get("Location"), got.header.Get("HX-Redirect"), inPanel.Path)
}

// pageAt is the row of the page at address, if there is one.
func pageAt(address string) *row {
	for _, r := range everyRoute() {
		if r.route == address && r.place != "" {
			return &r
		}
	}
	return nil
}

// listsWhatTheUserMayOpen asks for the sidebar, which leaves out each page a
// check refuses the user, and nothing else.
func listsWhatTheUserMayOpen(t *testing.T, s *site) {
	s.everyWay("GET /admin/ir/nav", "/admin/ir/nav", func(a ask, st style) {
		s.keepsOut(t, a, st)
		all := shownBy(s.send(prepared{ask: a, style: st}, signedInUser), titles)
		if !slices.Contains(all, "report-list") || !slices.Contains(all, "invoices") {
			t.Fatalf("the sidebar lists only %q", all)
		}
		checks := s.checksBut([]string{panelCheck})
		for _, name := range checks {
			got := s.send(prepared{ask: a, style: st}, signedInUser, name)
			want := slices.DeleteFunc(slices.Clone(all), func(place string) bool {
				return !s.places[place].mayBeReadBy(signedInUser, []string{name})
			})
			if listed := shownBy(got, titles); got.status != http.StatusOK || !slices.Equal(listed, want) {
				t.Errorf("%s %s (%s) lists %q for a user refused by %s, wants %q", a.method, a.url, st.name, listed, name, want)
			}
		}
		if left := shownBy(s.send(prepared{ask: a, style: st}, signedInUser, checks...), titles); len(left) > 0 {
			t.Errorf("%s %s (%s) lists %q for a user whom every check refuses", a.method, a.url, st.name, left)
		}
	})
}

// A page that needs no sign-in has the panel's sidebar around it. Whom the
// sign-in doesn't let through it lists only the pages that need none either.
func TestTheSidebarAroundAPageForAnyone(t *testing.T) {
	s := theSite()
	status := prepared{ask: ask{method: http.MethodGet, url: "/admin/settings/status"}, style: styles[0]}
	all := shownBy(s.send(status, signedInUser), titles)
	if !slices.Contains(all, "report-list") || !slices.Contains(all, "invoices") {
		t.Fatalf("the sidebar lists only %q", all)
	}
	open := []string{"password-reset", "status"}
	for _, who := range withoutAccount {
		if got := shownBy(s.send(status, who), titles); !slices.Equal(got, open) {
			t.Errorf("the sidebar lists %q for %s, wants %q", got, who.name, open)
		}
	}
	if got := shownBy(s.send(status, signedInUser, panelCheck), titles); !slices.Equal(got, open) {
		t.Errorf("the sidebar lists %q for a user the panel refuses, wants %q", got, open)
	}
}

// everyWay calls try with each method route takes, in each style.
func (s *site) everyWay(route, url string, try func(ask, style)) {
	for _, method := range methodsOf(route) {
		for _, st := range styles {
			try(ask{method: method, url: url}, st)
		}
	}
}

// keepsOut checks that a request without an account is answered with the
// sign-in, and one of a user whom the panel refuses with its refusal.
func (s *site) keepsOut(t *testing.T, a ask, st style) {
	t.Helper()
	for _, who := range withoutAccount {
		got := s.send(prepared{ask: a, style: st}, who)
		if !st.isSignIn(got) || len(got.did) > 0 {
			t.Errorf("%s %s (%s) as %s: wants the sign-in\n%s", a.method, a.url, st.name, who.name, got)
		}
		s.noLeak(t, a, st, who, nil, got)
	}
	got, want := s.send(prepared{ask: a, style: st}, signedInUser, panelCheck), s.checks[panelCheck]
	if got.status != want.status || got.body != want.body || len(got.did) > 0 {
		t.Errorf("%s %s (%s) as a user the panel refuses: wants a %d, %q\n%s", a.method, a.url, st.name, want.status, want.body, got)
	}
}

// Events //

// streamsWhatTheUserMayHear opens the panel's event stream, which anyone may:
// the login page has one too. What is sent to everyone goes only to who is
// signed in and may use the panel, and what is sent to one user only to them.
func streamsWhatTheUserMayHear(t *testing.T, s *site) {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	server := httptest.NewServer(s.mux)
	t.Cleanup(server.Close)
	t.Cleanup(cancel) // ends the streams, which the server waits for

	refused := asker{name: "a user the panel refuses", account: ada}
	listeners := map[asker][]string{
		guest:        {"to a guest"},
		removed:      {"to someone whose account was removed"},
		refused:      {"to ada", "to a user the panel refuses"},
		signedInUser: {"to everyone", "to the panel", "to ada", "to a signed-in user"},
		someoneElse:  {"to everyone", "to the panel", "to grace", "to someone else"},
	}
	broker := s.app.Broker()
	streams := map[asker]func() []string{}
	for who := range listeners {
		s.mu.Lock()
		s.gone, s.barred = who.gone, map[string]bool{panelCheck: who == refused}
		s.mu.Unlock()
		streams[who] = s.listen(t, ctx, server, broker, who)
	}
	broker.Broadcast("to everyone", nil)
	broker.ForPanel("/admin").Broadcast("to the panel", nil)
	broker.ForPanel("/elsewhere").Broadcast("to another panel", nil)
	broker.SendToUser(ada.GetID(), "to ada", nil)
	broker.SendToUser(grace.GetID(), "to grace", nil)
	for who := range listeners {
		broker.SendToSession(browserOf(who), "to "+who.name, nil)
		broker.SendToSession(browserOf(who), "the end", nil)
	}
	for who, want := range listeners {
		if got := streams[who](); !slices.Equal(got, want) {
			t.Errorf("GET /admin/ir/sse: the stream of %s gets %q, wants %q", who.name, got, want)
		}
	}
}

// browserOf is the ID of who's browser, which it has without signing in.
func browserOf(who asker) string { return "browser-" + dashed(who.name) }

// listen opens who's event stream. The function it returns gives the events
// that came before "the end".
func (s *site) listen(t *testing.T, ctx context.Context, server *httptest.Server, broker *sse.Broker, who asker) func() []string {
	t.Helper()
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, server.URL+"/admin/ir/sse", nil)
	if err != nil {
		t.Fatal(err)
	}
	for _, cookie := range s.session(who.account) {
		request.AddCookie(cookie)
	}
	request.AddCookie(&http.Cookie{Name: s.config.AnonCookieName(), Value: browserOf(who)})
	response, err := server.Client().Do(request)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = response.Body.Close() })
	if response.StatusCode != http.StatusOK || response.Header.Get("Content-Type") != "text/event-stream" {
		t.Fatalf("the stream of %s was answered %d, %s", who.name, response.StatusCode, response.Header.Get("Content-Type"))
	}

	events := make(chan string)
	go func() {
		defer close(events)
		lines := bufio.NewScanner(response.Body)
		for lines.Scan() {
			data, ok := strings.CutPrefix(lines.Text(), "data: ")
			var event sse.StreamMessage
			if !ok || json.Unmarshal([]byte(data), &event) != nil {
				continue
			}
			select {
			case events <- event.Type:
			case <-ctx.Done():
				return
			}
		}
	}()
	// The stream is open a moment before it gets events.
	for ready := false; !ready; {
		broker.SendToSession(browserOf(who), "ready", nil)
		select {
		case _, ready = <-events:
			if !ready {
				t.Fatalf("the stream of %s ended", who.name)
			}
		case <-time.After(5 * time.Millisecond):
		}
	}
	return func() []string {
		var got []string
		for event := range events {
			switch event {
			case "ready":
			case "the end":
				return got
			default:
				got = append(got, event)
			}
		}
		return append(got, "no end")
	}
}
