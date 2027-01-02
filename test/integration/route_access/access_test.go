// Package route_access_test asks for every route Iridium registers as each of
// those who may not reach it: a guest, someone whose account was removed, and
// a signed-in user whom one of the route's own checks refuses. everyRoute says
// who may reach what.
package route_access_test

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html"
	"maps"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/network/helpers"
	"github.com/goiridium/iridium/network/routes"
)

func TestEveryRouteIsInTheTable(t *testing.T) {
	s := theSite()
	registered, stated, guarding := map[string]bool{}, map[string]bool{}, map[string]bool{}
	for _, route := range s.routes {
		registered[route] = true
	}
	for _, r := range everyRoute() {
		if stated[r.route] {
			t.Errorf("the table says twice who may reach %s", r.route)
		}
		stated[r.route] = true
		for _, name := range slices.Concat(namesOf(r.checks), r.needs) {
			guarding[name] = true
		}
		for _, a := range r.asks {
			if a.status == 0 && a.shows == "" && a.does == "" {
				t.Errorf("the table doesn't say how to tell an answer of %s", r.route)
			}
		}
		if r.own == nil && len(r.asks) == 0 {
			t.Errorf("the table doesn't say how to ask for %s", r.route)
		}
	}
	missingFrom(t, stated, registered, "%s is registered, and the table doesn't say who may reach it")
	missingFrom(t, registered, stated, "the table says who may reach %s, which isn't registered")
	missingFrom(t, guarding, s.checks, "the app's check %q guards no route in the table")
	missingFrom(t, s.checks, guarding, "the table names a check %q that the app doesn't have")
}

// missingFrom reports each name in names that isn't in known.
func missingFrom[V, W any](t *testing.T, known map[string]V, names map[string]W, problem string) {
	t.Helper()
	for _, name := range slices.Sorted(maps.Keys(names)) {
		if _, ok := known[name]; !ok {
			t.Errorf(problem, name)
		}
	}
}

func TestEveryRouteRefusesWhoMayNotReachIt(t *testing.T) {
	s := theSite()
	for _, r := range everyRoute() {
		t.Run(r.route, func(t *testing.T) {
			if r.own != nil {
				r.own(t, s)
				return
			}
			for _, a := range r.everyAsk() {
				for _, st := range styles {
					s.try(t, r, a, st)
				}
			}
		})
	}
}

// try sends a request as everyone it must refuse, and then as someone it must
// let in. Whoever it must refuse sends what someone with access would: the
// state of the form, for one, was given out before they lost it.
func (s *site) try(t *testing.T, r row, a ask, st style) {
	t.Helper()
	fail := func(who, want string, got answer) {
		t.Helper()
		t.Errorf("%s %s (%s) as %s: wants %s\n%s", a.method, a.url, st.name, who, want, got)
	}

	req := s.prepare(t, a, st, signedInUser)
	for _, who := range withoutAccount {
		if r.reach == anyone {
			got := s.send(s.prepare(t, a, st, who), who)
			if missing := a.missing(got); missing != "" {
				fail(who.name, missing, got)
			}
			s.noLeak(t, a, st, who, nil, got)
			continue
		}
		got := s.send(req, who)
		if !st.isSignIn(got) {
			fail(who.name, "the sign-in", got)
		} else if len(got.did) > 0 {
			fail(who.name, "nothing done before the sign-in", got)
		}
		s.noLeak(t, a, st, who, nil, got)
	}

	wrongMethod := func(got answer) bool { return a.otherMethod && got.status == http.StatusMethodNotAllowed }
	checks := namesOf(r.checks)
	for _, name := range checks {
		got, want := s.send(req, signedInUser, name), s.checks[name]
		if !wrongMethod(got) && (got.status != want.status || got.body != want.body) {
			fail("a user refused by "+name, fmt.Sprintf("a %d, %q", want.status, want.body), got)
		} else if slices.ContainsFunc(got.did, beyondLookup) {
			fail("a user refused by "+name, "nothing done before the check", got)
		}
		s.noLeak(t, a, st, signedInUser, []string{name}, got)
	}

	// Everything else refuses them, so a check the table leaves out shows here,
	// and so does an answer that tells of another place.
	others := s.checksBut(checks)
	if len(r.needs) > 0 {
		got := s.send(req, signedInUser, others...)
		if !wrongMethod(got) && got.status != http.StatusNotFound || slices.ContainsFunc(got.did, beyondLookup) {
			fail("a user who can do nothing with the answer", "a 404", got)
		}
		s.noLeak(t, a, st, signedInUser, others, got)
		others = s.checksBut(slices.Concat(checks, r.needs))
	}
	if r.reach == recipient {
		got := s.send(req, someoneElse, others...)
		if a.shows != "" && strings.Contains(got.body, a.shows) || a.does != "" && slices.Contains(got.did, a.does) {
			fail(someoneElse.name, "nothing of another user's", got)
		}
		s.noLeak(t, a, st, someoneElse, others, got)
	}
	got := s.send(req, signedInUser, others...)
	if missing := a.missing(got); missing != "" {
		fail("a user whom every check of the route lets in", missing, got)
	}
	s.noLeak(t, a, st, signedInUser, others, got)
}

// namesOf are the names of checks.
func namesOf(checks []check) []string {
	var names []string
	for _, c := range checks {
		names = append(names, c.name)
	}
	return names
}

// checksBut are the app's checks except names.
func (s *site) checksBut(names []string) []string {
	return slices.DeleteFunc(slices.Sorted(maps.Keys(s.checks)), func(name string) bool { return slices.Contains(names, name) })
}

// A check that refuses some records has to be told of the one in the address,
// by everything in its context that tells of a record. So has the callback it
// guards.
func TestEveryCheckIsToldOfTheRecordInTheAddress(t *testing.T) {
	s := theSite()
	type mistake struct {
		check
		told told
	}
	requests := map[mistake][]string{}
	heard := map[string]bool{}
	for _, r := range everyRoute() {
		for _, a := range r.asks {
			req := s.prepare(t, a, byHTMX, signedInUser)
			got := s.send(req, signedInUser, s.checksBut(slices.Concat(namesOf(r.checks), r.needs))...)
			for _, c := range r.checks {
				for _, told := range got.told[c.name] {
					heard[told.by] = true
					if m := (mistake{c, told}); told.id != c.record {
						requests[m] = append(requests[m], a.method+" "+req.url)
					}
				}
			}
		}
	}
	var problems []string
	for m, wrong := range requests {
		problems = append(problems, fmt.Sprintf("%s tells %q of record %q by %s, and its address is about %q (%d such requests)",
			wrong[0], m.name, m.told.id, m.told.by, m.record, len(wrong)))
	}
	slices.Sort(problems)
	for _, problem := range problems {
		t.Error(problem)
	}
	if want := []string{"GetRecordID", "Model", "Models", "Param id", "Param line"}; !slices.Equal(slices.Sorted(maps.Keys(heard)), want) {
		t.Errorf("the checks were told of records only by %q", slices.Sorted(maps.Keys(heard)))
	}
}

// Who asks //

// asker is someone who sends a request.
type asker struct {
	name    string
	account account // whose session their browser has, if any
	gone    bool    // the account has been removed since
}

func (a asker) hasAccount() bool { return a.account != "" && !a.gone }

var (
	guest        = asker{name: "a guest"}
	removed      = asker{name: "someone whose account was removed", account: ada, gone: true}
	signedInUser = asker{name: "a signed-in user", account: ada}
	someoneElse  = asker{name: "someone else", account: grace}

	withoutAccount = []asker{guest, removed}
)

// style is a way to send a request, by which the sign-in chooses its answer.
type style struct {
	name     string
	header   map[string]string
	isSignIn func(answer) bool
}

var byHTMX = style{"by htmx", map[string]string{"HX-Request": "true"}, func(got answer) bool {
	return got.status == http.StatusOK && got.body == "" && leadsToLogin(got.header.Get("HX-Redirect")) &&
		got.header.Get(routes.SignInHeader) == "true"
}}

var styles = []style{
	{"as a page", nil, func(got answer) bool {
		return got.status == http.StatusSeeOther && leadsToLogin(got.header.Get("Location"))
	}},
	byHTMX,
	{"by a script", map[string]string{"Wrap": "false"}, func(got answer) bool {
		return got.status == http.StatusUnauthorized && strings.HasPrefix(got.body, "Your session ended.")
	}},
}

func leadsToLogin(address string) bool {
	path, _, _ := strings.Cut(address, "?")
	return path == "/admin/login"
}

// Requests //

// methodsOf are the methods a route takes.
func methodsOf(route string) []string {
	method, _, ok := strings.Cut(route, " ")
	switch {
	case !ok:
		return []string{http.MethodGet, http.MethodHead, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete, http.MethodOptions}
	case method == http.MethodGet:
		return []string{http.MethodGet, http.MethodHead} // net/http gives it a HEAD too
	}
	return []string{method}
}

// everyAsk are the row's requests, and its first with each other method the
// route takes.
func (r row) everyAsk() []ask {
	asks := slices.Clone(r.asks)
	for _, method := range methodsOf(r.route) {
		if method != r.asks[0].method {
			other := r.asks[0]
			other.method, other.otherMethod = method, true
			asks = append(asks, other)
		}
	}
	return asks
}

// missing says what an answer lacks to be the one of the route's handler, or "".
func (a ask) missing(got answer) string {
	switch {
	case a.otherMethod:
		// What to make of the method is up to the handler.
		if got.status != http.StatusOK && got.status != http.StatusMethodNotAllowed && got.status != a.status {
			return "a 200 or a 405"
		}
	case a.status != 0 && got.status != a.status:
		return fmt.Sprintf("a %d", a.status)
	case !strings.Contains(got.body, a.shows):
		return fmt.Sprintf("%q in the answer", a.shows)
	case a.does != "" && !slices.Contains(got.did, a.does):
		return fmt.Sprintf("the app to have %s", a.does)
	}
	return ""
}

// prepared is a request with what the app gave out for it.
type prepared struct {
	ask
	style   style
	feid    string
	state   string
	cookies []*http.Cookie // that came with the form, besides the session's
}

var (
	formID      = regexp.MustCompile(`<form id="([^"]+)"`)
	formState   = regexp.MustCompile(`data-iridium-state-token="([^"]+)"`)
	toasts      = regexp.MustCompile(`<!--iridium-toasts:([A-Za-z0-9+/=]+)-->`)
	toastButton = regexp.MustCompile(`hx-post="([^"]+/invoke[^"]*)"`)
)

// prepare has the app give who the form a request is sent from, or the toast
// whose button sends it.
func (s *site) prepare(t *testing.T, a ask, st style, who asker) prepared {
	t.Helper()
	req := prepared{ask: a, style: st}
	if a.button {
		got := s.send(prepared{ask: ask{method: http.MethodPost, url: "/admin/header-actions/nav-top"}, style: byHTMX}, who)
		var sent []notification.NotifySSE
		if found := toasts.FindStringSubmatch(got.body); found != nil {
			data, _ := base64.StdEncoding.DecodeString(found[1])
			_ = json.Unmarshal(data, &sent)
		}
		if len(sent) != 1 || !toastButton.MatchString(sent[0].HTML) {
			t.Fatalf("the logo sent no toast with a button\n%s", got)
		}
		req.url = html.UnescapeString(toastButton.FindStringSubmatch(sent[0].HTML)[1])
	}
	if a.form != "" {
		got := s.send(prepared{ask: ask{method: http.MethodGet, url: a.form}, style: byHTMX}, who)
		id, state := formID.FindStringSubmatch(got.body), formState.FindStringSubmatch(got.body)
		if id == nil || state == nil {
			t.Fatalf("%s has no form for %s\n%s", a.form, who.name, got)
		}
		req.feid, req.state = id[1], html.UnescapeString(state[1])
		req.cookies = slices.DeleteFunc(got.cookies, func(cookie *http.Cookie) bool { return cookie.Name == s.config.SessionCookieName() })
	}
	return req
}

// answer is what a request got, and what it did in the app.
type answer struct {
	status  int
	header  http.Header
	body    string
	cookies []*http.Cookie
	did     []string          // in the app
	told    map[string][]told // the records its checks and callbacks were told of
}

func (a answer) String() string {
	body := a.body
	if len(body) > 300 {
		body = body[:300] + "..."
	}
	return fmt.Sprintf("  it got a %d, %q, and the app has %q", a.status, body, a.did)
}

// send sends a request as who, while the checks named in barred refuse them.
func (s *site) send(req prepared, who asker, barred ...string) answer {
	s.mu.Lock()
	s.barred = map[string]bool{}
	for _, name := range barred {
		s.barred[name] = true
	}
	s.gone, s.log, s.told = who.gone, nil, map[string][]told{}
	s.inbox = []*notification.Record{{
		ID: "letter", UserID: ada.GetID(), Title: secret("letter"), Type: "info", CreatedAt: time.Now(),
		Actions: []notification.ActionInvocation{{ID: "button", Key: "approve", Payload: json.RawMessage(`""`)}},
	}}
	s.mu.Unlock()

	r := req.http()
	for _, cookie := range slices.Concat(req.cookies, s.session(who.account)) {
		r.AddCookie(cookie)
	}
	w := httptest.NewRecorder()
	s.mux.ServeHTTP(w, r)

	s.mu.Lock()
	defer s.mu.Unlock()
	return answer{w.Code, w.Header(), strings.TrimSpace(w.Body.String()), w.Result().Cookies(), slices.Clone(s.log), s.told}
}

// http is the request as a browser sends it.
func (p prepared) http() *http.Request {
	address, err := url.Parse(p.url)
	if err != nil {
		panic(err)
	}
	values := url.Values{}
	maps.Copy(values, p.body)
	if p.form != "" {
		query := address.Query()
		query.Set("feid", p.feid)
		address.RawQuery = query.Encode()
		values.Set(helpers.StateFieldName, p.state)
	}
	body, contentType := bytes.NewBufferString(values.Encode()), "application/x-www-form-urlencoded"
	if p.file {
		body, contentType = upload(values)
	}
	r := httptest.NewRequest(p.method, address.String(), body)
	r.Header.Set("Content-Type", contentType)
	r.Header.Set(helpers.StateHeaderName, p.state)
	for _, header := range []map[string]string{p.header, p.style.header} {
		for name, value := range header {
			r.Header.Set(name, value)
		}
	}
	return r
}

// upload is the body of a request with a file for the field Document.
func upload(values url.Values) (*bytes.Buffer, string) {
	body := &bytes.Buffer{}
	parts := multipart.NewWriter(body)
	for name := range values {
		_ = parts.WriteField(name, values.Get(name))
	}
	file, _ := parts.CreateFormFile("Document", "upload.txt")
	_, _ = file.Write([]byte("text"))
	_ = parts.Close()
	return body, parts.FormDataContentType()
}

// session returns the cookies of a browser in which who has signed in.
func (s *site) session(who account) []*http.Cookie {
	if who == "" {
		return nil
	}
	if s.sessions[who] == nil {
		w := httptest.NewRecorder()
		s.app.Middleware(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if err := s.guard.SignIn(w, r, who); err != nil {
				panic(err)
			}
		})).ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
		s.sessions[who] = w.Result().Cookies()
	}
	return s.sessions[who]
}

// Answers //

// beyondLookup tells whether something a request did is more than finding the
// record that a check is about.
func beyondLookup(did string) bool { return !strings.HasPrefix(did, "found ") }

var (
	secrets = regexp.MustCompile(`secret\.([a-z0-9-]+)\.`)
	titles  = regexp.MustCompile(`title\.([a-z0-9-]+)\.`)
)

// shownBy are the places that an answer shows the secrets of, or the titles, in
// order.
func shownBy(got answer, what *regexp.Regexp) []string {
	text := got.body
	for _, values := range got.header {
		text += " " + strings.Join(values, " ")
	}
	var found []string
	for _, match := range what.FindAllStringSubmatch(text, -1) {
		found = append(found, match[1])
	}
	slices.Sort(found)
	return slices.Compact(found)
}

// noLeak checks that an answer shows nothing of a place that refuses who got
// it, be it only its title.
func (s *site) noLeak(t *testing.T, a ask, st style, who asker, barred []string, got answer) {
	t.Helper()
	for _, name := range append(shownBy(got, secrets), shownBy(got, titles)...) {
		place, ok := s.places[name]
		if !ok {
			t.Errorf("%s %s (%s) shows something of %s, which isn't in the table", a.method, a.url, st.name, name)
			continue
		}
		if place.mayBeReadBy(who, barred) {
			continue
		}
		refused := strings.Join(barred, ", ")
		if len(barred) > 10 {
			refused = "every check that isn't the route's"
		}
		t.Errorf("%s %s (%s) as %s, refused by %q, shows something of %s", a.method, a.url, st.name, who.name, refused, name)
	}
}

// mayBeReadBy tells whether who may reach the row's route while the checks
// named in barred refuse them. The checks let a guest through.
func (r row) mayBeReadBy(who asker, barred []string) bool {
	if !who.hasAccount() {
		return r.reach == anyone
	}
	if r.reach == recipient && who.account != ada {
		return false
	}
	return !slices.ContainsFunc(r.checks, func(c check) bool { return slices.Contains(barred, c.name) })
}
