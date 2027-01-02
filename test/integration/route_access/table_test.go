package route_access_test

import (
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// reach is who a route is for, before its checks refuse anyone.
//
// The pages of a tenant need one more: its members. try then asks for them as
// grace too, a member of another tenant, as it does for what is a recipient's.
type reach string

const (
	signedIn  reach = "signed in"
	anyone    reach = "anyone"
	recipient reach = "its recipient"
)

// row says who may reach a route, and how to ask for it.
type row struct {
	route  string   // the pattern, as it is registered
	reach  reach    // who it is for
	checks []check  // refuse who they bar, each on its own
	needs  []string // the checks of what the answer is for: nobody gets it whom all refuse
	place  string   // whose secret the route gives away
	asks   []ask    // requests that get an answer when nothing refuses them

	// own tests a route the askers of the others don't fit.
	own func(*testing.T, *site)
}

// check is an access check in front of a route.
type check struct {
	name   string
	record string // the ID of the record it is about, if it is about one
}

// ask is a request for a route, and what tells that its handler answered: one
// of status, shows and does at least.
type ask struct {
	method string // the route's own, or any other it takes
	url    string
	header map[string]string
	body   url.Values
	file   bool   // the body is an upload
	form   string // the form it is sent from, whose ID and state it carries
	button bool   // the address is on a toast, which another action sends

	status int    // the answer's
	shows  string // is in the answer
	does   string // is in the app's log

	// otherMethod marks a request with a method the route takes besides the
	// one it is for, which its handler may refuse.
	otherMethod bool
}

// The table //

// everyRoute says who may reach each route of the app. Whoever adds a route
// states it here: TestEveryRouteIsInTheTable fails on one that is missing.
func everyRoute() []row {
	admin := place{at: "/admin", reach: signedIn}.with(panelCheck)

	// The resource: a page of each type, each with all a page can have.
	reports := admin.in("/reports", "reports")
	list := reports.in("", "report list")
	create := reports.in("/new", "new report")
	edit := reports.in("/{id}/edit", "report")
	line := edit.in("/lines/{line}/edit", "report line")
	guide := reports.in("/guide", "guide")

	// The navigation groups.
	settings := admin.in("/settings", "settings")
	billing := settings.in("/billing", "billing")
	status := settings.in("/status", "status")
	terms := settings.in("/terms", "terms")

	// A page beneath the login page needs the sign-in like any other, unless it
	// says otherwise.
	help := admin.in("/login/help", "sign-in help")
	reset := admin.in("/login/reset", "password reset")

	outside := place{reach: anyone}

	return slices.Concat(
		// The panel.
		[]row{
			{route: "/admin/{path...}", reach: anyone, own: nothingElse},
			{route: "/admin", reach: signedIn, checks: admin.checks, own: opensTheFirstPage("/admin")},
			{route: "GET /admin/{$}", reach: signedIn, checks: admin.checks, own: opensTheFirstPage("/admin/")},
			{route: "GET /admin/ir/nav", reach: signedIn, checks: admin.checks, own: listsWhatTheUserMayOpen},
			{route: "GET /admin/ir/sse", reach: anyone, own: streamsWhatTheUserMayHear},
		},
		admin.login(), help.small(), reset.forAnyone().small(),
		admin.runs("/header-actions/nav-top", "logo"),
		admin.action("/header-actions/action", "panel action").callback(),
		admin.action("/header-actions/action-form", "panel action form").modal(starts),
		admin.menu("/menu/menu-actions", "user menu", starts),
		admin.notifications(),
		admin.in("/staff-form", "staff form").page(),
		admin.in("/staff-form", "staff form").form(starts),
		admin.in("/staff-form", "staff form").feed(),
		admin.in("/staff-table", "staff table").page(),
		admin.in("/staff-table", "staff table").table(),
		admin.in("/staff-table", "staff table").tableActions(opensOnClick),

		// The resource.
		list.page(), list.table(), list.tableActions(opensOnDoubleClick),
		list.in("/numbers", "report list numbers").widget(),
		list.in("/chart", "report list chart").widget(),
		list.extras(starts), list.in("/nested/page", "report list nested").small(),

		create.page(), create.form(starts), create.search(),
		create.in("/chart", "new report chart").widget(),
		create.in("/note", "new report note").formWidget(starts),
		create.extras(starts), create.in("/nested/page", "new report nested").small(),

		edit.page(), edit.form(edits), edit.search(),
		edit.in("/rows", "report rows").tableWidget(opensOnClick),
		edit.in("/note", "report note").formWidget(edits),
		edit.extras(edits),
		line.page(), line.form(edits), line.search(),
		line.in("/note", "report line note").formWidget(edits),
		line.extras(edits), line.in("/nested/page", "report line nested").small(),

		guide.page(),
		guide.in("/note", "guide note").formWidget(starts),
		guide.in("/rows", "guide rows").tableWidget(opensOnDoubleClick),
		guide.extras(starts), guide.in("/nested/page", "guide nested").small(),

		// The navigation groups. Two of their pages need no sign-in; what is
		// under a page answers to its checks, and says for itself whether it
		// needs the sign-in.
		settings.in("/profile", "profile").small(),
		billing.in("/invoices", "invoices").small(),
		status.forAnyone().small(),
		status.in("/nested/history", "status history").small(),
		terms.small(),
		terms.in("/nested/summary", "terms summary").forAnyone().small(),

		// The app's pages outside its panels.
		outside.in("/public-form", "public form").page(),
		outside.in("/public-form", "public form").form(starts),
		outside.in("/public-form", "public form").feed(),
		outside.in("/public-table", "public table").page(),
		outside.in("/public-table", "public table").table(),
		outside.in("/public-table", "public table").tableActions(opensOnDoubleClick),

		// Files.
		[]row{
			outside.row("/static/assets/", ask{url: "/static/assets/css/iridium.css", status: http.StatusOK}),
			outside.row("/static/registered/", ask{url: "/static/registered/app/route-access.css", shows: "a{}"}),
			outside.row("/favicon.ico", ask{url: "/favicon.ico", shows: "<svg/>"}),
			outside.row("/app.js", ask{url: "/app.js", shows: ";"}),
		},
	)
}

// Places //

// place is a part of the app with routes of its own: its address, whose secret
// it shows, and the checks in front of it.
type place struct {
	at     string
	name   string
	checks []check
	reach  reach
}

// panelCheck is the check that the panel makes once it knows the user. Like the
// sign-in, it is behind SkipAuth.
const panelCheck = "panel"

// in is a place beneath p with a check of its own, called name. Everything that
// refuses p refuses it too.
func (p place) in(at, name string) place {
	p.at, p.name = p.at+at, name
	return p.with(name)
}

// action is an action beneath p, with its three checks.
func (p place) action(at, name string) place {
	return p.in(at, name).with(name+" hidden", name+" disabled")
}

// with is p with more checks of its own.
func (p place) with(names ...string) place {
	p.checks = slices.Clone(p.checks)
	for _, name := range names {
		p.checks = append(p.checks, check{name, recordIn(p.at)})
	}
	return p
}

// forAnyone is p without the sign-in.
func (p place) forAnyone() place {
	p.reach = anyone
	p.checks = slices.DeleteFunc(slices.Clone(p.checks), func(c check) bool { return c.name == panelCheck })
	return p
}

// row is a route of p. An ask without a method takes the route's.
func (p place) row(route string, asks ...ask) row {
	method, _, ok := strings.Cut(route, " ")
	if !ok {
		method = http.MethodGet
	}
	for i := range asks {
		if asks[i].method == "" {
			asks[i].method = method
		}
	}
	return row{route: route, reach: p.reach, checks: p.checks, place: p.name, asks: asks}
}

// url fills in the values of p's address, each record with another ID.
func (p place) url(path string) string { return fillIn.Replace(p.at + path) }

var (
	fillIn      = strings.NewReplacer("{id}", "1", "{line}", "2", "{iridiumRow}", "3", "{iridiumColumn}", "Status")
	recordNames = regexp.MustCompile(`\{(id|line|iridiumRow)\}`)
)

// recordIn is the ID of the record that a request for address is about, or "":
// the last one it names, or the one selected for a bulk action.
func recordIn(address string) string {
	if strings.Contains(address, "/bulk-actions/") {
		return selected
	}
	names := recordNames.FindAllString(address, -1)
	if len(names) == 0 {
		return ""
	}
	return fillIn.Replace(names[len(names)-1])
}

func (p place) page() []row {
	return []row{p.row(p.at, ask{url: p.url(""), shows: secret(p.name)})}
}

// feed is the route the app adds to a page.
func (p place) feed() []row {
	p.name += " feed"
	return []row{p.row("GET "+p.at+"/feed", ask{url: p.url("/feed"), shows: secret(p.name), does: "ran " + p.name})}
}

func (p place) widget() []row {
	return []row{p.row("GET "+p.at+"/iridium-widget", ask{url: p.url("/iridium-widget"), shows: secret(p.name)})}
}

// small is a page that site.page makes.
func (p place) small() []row {
	return slices.Concat(
		p.page(),
		p.in("/numbers", p.name+" numbers").widget(),
		p.action("/header-actions/action", p.name+" action").callback(),
	)
}

// extras is what every page of the resource has besides its content.
func (p place) extras(opens formKind) []row {
	return slices.Concat(
		p.feed(),
		p.action("/header-actions/action", p.name+" action").callback(),
		p.action("/header-actions/action-form", p.name+" action form").modal(opens),
		p.in("/tab", p.name+" tab").small(),
	)
}

// Forms //

type formKind int

const (
	starts formKind = iota // a new record
	edits                  // the record its route names
)

func (p place) form(kind formKind) []row {
	route, at := p.at+"/form", p.url("/form")
	typed := url.Values{"Name": {secret(p.name)}}
	record := ""
	if kind != starts {
		record = recordIn(p.at)
	}
	file := map[string]string{"Upload-File-Name": "Document"}

	stored := ask{url: at + "/upload?id=" + storedFile, header: file, form: at, shows: secret(p.name), does: "opened a file of " + p.name}
	if kind == starts {
		// A new record has no file to open.
		stored.status, stored.shows, stored.does = http.StatusBadRequest, "Invalid file path", ""
	}
	return []row{
		p.row("GET "+route, ask{url: at, shows: secret(p.name) + record}),
		p.row("POST "+route, ask{url: at, form: at, body: typed, shows: secret(p.name)}),
		p.row("POST "+route+"/live", ask{url: at + "/live", form: at, body: typed, header: map[string]string{"X-Iridium-Field": "Name"}, shows: secret(p.name)}),
		p.row("POST "+route+"/action", ask{url: at + "/action", form: at, body: typed, does: strings.TrimSpace("submitted " + p.name + " " + record)}),
		p.row("GET "+route+"/upload", stored),
		p.row("POST "+route+"/upload",
			ask{url: at + "/upload", header: file, form: at, file: true, does: "uploaded to " + p.name},
			ask{url: at + "/upload?_method=DELETE&id=" + pendingFile, header: file, form: at, file: true, does: "discarded a file of " + p.name}),
		p.row("POST "+route+"/search", ask{url: at + "/search?field=Owner", form: at, body: typed, shows: secret(p.name), does: "searched " + p.name}),
	}
}

// formRefusal is the answer to a request that doesn't fit its form.
const formRefusal = "This form can no longer be continued. Reload it to continue."

// search is the route of a select's own search, which answers only outside a
// form. In one, the form's route does.
func (p place) search() []row {
	return []row{p.row("POST "+p.at+"/actions/search/Owner", ask{url: p.url("/actions/search/Owner"), status: http.StatusNotFound, shows: "404 page not found"})}
}

func (p place) formWidget(kind formKind) []row {
	return slices.Concat(p.widget(), p.form(kind), p.search())
}

// Actions //

func (p place) callback() []row {
	// Only a bulk action reads the records' IDs.
	return []row{p.row("POST "+p.at, ask{url: p.url(""), body: url.Values{"ids": {selected}}, does: "ran " + p.name})}
}

// runs is the callback of an action without a check.
func (p place) runs(at, name string) []row {
	p.at, p.name = p.at+at, name
	return p.callback()
}

// modal is the form an action opens.
func (p place) modal(kind formKind) []row {
	p.at += "/modal"
	return slices.Concat(p.form(kind), p.search())
}

// menu is a menu of actions, one of them with a submenu.
func (p place) menu(at, name string, kind formKind) []row {
	more := p.action(at+"/more", name+" more")
	return slices.Concat(
		p.action(at+"/menu", name).callback(),
		p.action(at+"/menu-form", name+" form").modal(kind),
		more.action("/menu-actions/item", name+" more item").callback(),
		more.action("/menu-actions/item-form", name+" more item form").modal(kind),
	)
}

// Tables //

type click int

const (
	opensOnClick click = iota
	opensOnDoubleClick
)

func (p place) table() []row {
	feid := "?feid=" + dashed(p.name)
	shows := func(path string) row {
		return p.row(p.at+path, ask{url: p.url(path) + feid, shows: secret(p.name)})
	}
	status := p.in("/table/inline/{iridiumColumn}/{iridiumRow}", p.name+" status")
	status = status.with(status.name+" hidden", status.name+" disabled", status.name+" read-only", status.name+" excluded")
	// The IDs of every record there is, for a bulk action to run on.
	selection := shows("/table/selection")
	selection.needs = []string{p.name + " bulk", p.name + " bulk hidden", p.name + " bulk disabled"}
	return []row{
		shows("/table"), shows("/table/data"), shows("/table/row"), selection,
		status.row(status.at, ask{method: http.MethodPost, url: status.url("") + feid, body: url.Values{"Status": {"closed"}}, does: "ran " + status.name}),
	}
}

func (p place) tableActions(opens click) []row {
	actions := func(at, name string, kind formKind) []row {
		return slices.Concat(
			p.action(at, p.name+" "+name).callback(),
			p.action(at+"-form", p.name+" "+name+" form").modal(kind),
		)
	}
	// A click has one check: its HiddenFn.
	click := p.in("/table/actions/{iridiumRow}/row-click", p.name+" click")
	doubleClick := p.in("/table/actions/{iridiumRow}/row-double-click", p.name+" double click")
	clicks := slices.Concat(click.callback(), doubleClick.modal(edits))
	if opens == opensOnClick {
		clicks = slices.Concat(click.modal(edits), doubleClick.callback())
	}
	// The row's menu refuses its actions while its button is disabled.
	menu := p
	menu.at += "/grouped-actions/{iridiumRow}/menu-actions"
	menu = menu.with(p.name + " row menu")
	return slices.Concat(
		actions("/header-actions/table/header-actions/header", "header", starts),
		actions("/table/bulk-actions/bulk", "bulk", starts),
		actions("/actions/table/actions/{iridiumRow}/row", "row", edits),
		menu.menu("", p.name+" menu", edits),
		clicks,
	)
}

func (p place) tableWidget(opens click) []row {
	return slices.Concat(p.widget(), p.table(), p.tableActions(opens))
}

// The panel's own routes //

// login is the sign-in page, whose form has no file and no select.
func (p place) login() []row {
	p = p.forAnyone()
	p.at += "/login"
	form := p.at + "/form"
	typed := url.Values{"Email": {"ada@example.com"}, "Password": {"wrong"}}
	return []row{
		p.row(p.at, ask{url: p.at, shows: `name="Password"`}),
		p.row("GET "+form, ask{url: form, shows: `name="Password"`}),
		p.row("POST "+form, ask{url: form, form: form, body: typed, shows: `name="Password"`}),
		p.row("POST "+form+"/live", ask{url: form + "/live", form: form, body: typed, header: map[string]string{"X-Iridium-Field": "Email"}, shows: `name="Password"`}),
		p.row("POST "+form+"/action", ask{url: form + "/action", form: form, body: typed, does: "looked up ada@example.com"}),
		p.row("GET "+form+"/upload", ask{url: form + "/upload", form: form, status: http.StatusBadRequest, shows: formRefusal}),
		p.row("POST "+form+"/upload", ask{url: form + "/upload", form: form, file: true, status: http.StatusBadRequest, shows: formRefusal}),
		p.row("POST "+form+"/search", ask{url: form + "/search", form: form, body: typed, status: http.StatusBadRequest, shows: formRefusal}),
	}
}

// notifications are ada's: one letter, with a button on it.
func (p place) notifications() []row {
	p.at, p.name, p.reach = p.at+"/ir/notifications", "letter", recipient
	approve := p.action("/actions/{key}/invoke", "approve")
	at, buttons := p.at, p.at+"/actions/approve/invoke"
	return []row{
		p.row("GET "+at, ask{url: at, shows: secret("letter")}),
		p.row("GET "+at+"/count", ask{url: at + "/count", shows: "ir-persisted-notifications-badge"}),
		p.row("POST "+at+"/{id}/read", ask{url: at + "/letter/read", status: http.StatusNoContent, does: "read a letter of ada"}),
		p.row("POST "+at+"/read-all", ask{url: at + "/read-all", status: http.StatusNoContent, does: "read every letter of ada"}),
		p.row("POST "+at+"/{id}/delete", ask{url: at + "/letter/delete", status: http.StatusNoContent, does: "deleted a letter of ada"}),
		p.row("POST "+at+"/delete-all", ask{url: at + "/delete-all", status: http.StatusNoContent, does: "deleted every letter of ada"}),
		approve.row("POST "+approve.at,
			ask{url: buttons + "?notification=letter&action=button", does: "ran approve"},
			ask{url: buttons, button: true, does: "ran approve"}),
	}
}
