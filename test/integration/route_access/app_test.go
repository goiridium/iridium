package route_access_test

import (
	"context"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing/fstest"
	"time"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/bootstrap/auth"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/action/actions"
	"github.com/goiridium/iridium/core/asset"
	"github.com/goiridium/iridium/core/auth/sessionguard"
	"github.com/goiridium/iridium/core/auth/user"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxaction"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxnotification"
	"github.com/goiridium/iridium/core/context/ctxpanel"
	"github.com/goiridium/iridium/core/context/ctxtable"
	"github.com/goiridium/iridium/core/context/ctxwidget"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/files"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/iridium"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/core/notification/slicestore"
	"github.com/goiridium/iridium/core/page"
	"github.com/goiridium/iridium/core/page/example"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/core/resource"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/core/table/tableactions"
	"github.com/goiridium/iridium/core/widget"
	"github.com/goiridium/iridium/core/widget/chart"
	"github.com/goiridium/iridium/core/widget/formwidget"
	"github.com/goiridium/iridium/core/widget/stats"
	"github.com/goiridium/iridium/core/widget/tablewidget"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/network/middleware"
	"github.com/goiridium/iridium/network/wrapper"
)

// record is the model of every table and form in the app.
type record struct {
	ID       string
	Name     string
	Status   string
	Owner    string
	Document string
}

// account is a user of the app.
type account string

func (a account) GetID() string { return string(a) }

const (
	// ada sends the requests. Nothing about this account changes from one to the
	// next but what the app's checks answer, and whether it still exists.
	ada = account("ada")
	// grace may do everything ada may.
	grace = account("grace")
)

// site is an app with at least one of everything that registers a route.
//
// Each check in it has a name, and refuses a signed-in user while that name
// is barred. It lets a guest through, so nothing but the sign-in stands between
// a guest and a route.
type site struct {
	mux    *http.ServeMux
	app    *iridium.IridiumApp
	config *config.IridiumConfig
	guard  *sessionguard.Guard
	// approve is an action on a notification.
	approve notification.IAction

	routes []string           // the patterns, as they were registered
	calls  map[string]bool    // the lines of Iridium's source that registered them
	checks map[string]refusal // what each check answers whom it refuses, by its name
	places map[string]row     // the table's rows, by the place whose secret they give away

	mu     sync.Mutex
	barred map[string]bool
	gone   bool              // ada's account has been removed
	log    []string          // what a request did to the app's data and callbacks
	told   map[string][]told // the records a request's checks and callbacks were told of, by their names
	inbox  []*notification.Record

	sessions map[account][]*http.Cookie // of who has signed in
}

// note adds to what the current request did.
func (s *site) note(what, name string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.log = append(s.log, what+" "+name)
}

// secret is text that only who may reach the place called name may read, and
// title the name of a page in the navigation.
func secret(name string) string { return "secret." + dashed(name) + "." }
func title(name string) string  { return "title." + dashed(name) + "." }

func dashed(name string) string { return strings.ReplaceAll(name, " ", "-") }

// Checks //

// refusal is a check's answer to whom it refuses.
type refusal struct {
	status int
	body   string
}

var (
	// denied is the answer of a check that gives no reason of its own.
	denied = refusal{http.StatusForbidden, "Access denied"}
	// absent is the answer of a column that is left out of the table.
	absent = refusal{http.StatusNotFound, "404 page not found"}
)

// refuses tells whether the check called name refuses who sent the request.
func (s *site) refuses(name string, ctx ctxbase.CustomContext) bool {
	s.tell(name, ctx)
	_, signedIn := ctx.User()
	s.mu.Lock()
	defer s.mu.Unlock()
	return signedIn && s.barred[name]
}

// authorize is the check called name, as an Authorize.
func authorize[C ctxbase.CustomContext](s *site, name string) func(C) (auth.Response, error) {
	s.checks[name] = refusal{http.StatusForbidden, "Refused by " + name}
	return func(ctx C) (auth.Response, error) {
		if s.refuses(name, ctx) {
			return auth.Deny(s.checks[name].body), nil
		}
		return auth.Allow(), nil
	}
}

// gate is the check called name, as a middleware.
func (s *site) gate(name string) func(http.Handler) http.Handler {
	s.checks[name] = refusal{http.StatusForbidden, "Refused by " + name}
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if ctx := ctxbase.NewContext(r, w); s.refuses(name, &ctx) {
				http.Error(w, s.checks[name].body, s.checks[name].status)
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// hide is the check called name, as a HiddenFn or DisabledFn.
func hide[C ctxbase.CustomContext](s *site, name string) func(C) (bool, error) {
	s.checks[name] = denied
	return func(ctx C) (bool, error) { return s.refuses(name, ctx), nil }
}

// told is the ID of a record that a check or a callback was told of, and what
// told it: a part of its context.
type told struct{ by, id string }

// tell notes the records that ctx tells the check or callback called name of.
func (s *site) tell(name string, ctx ctxbase.CustomContext) {
	var ids []told
	model := func(m *record) {
		if m == nil {
			m = &record{}
		}
		ids = append(ids, told{"Model", m.ID})
	}
	switch ctx := ctx.(type) {
	case *ctxpanel.PanelPageRecord[record]:
		model(ctx.Model)
		ids = append(ids, told{"GetRecordID", ctx.GetRecordID()})
	case *ctxtable.TableRowAction[record]:
		model(ctx.Model)
		ids = append(ids, told{"Param id", ctx.Param("id")})
	case *ctxtable.InlineEdit[record]:
		model(ctx.Model)
		ids = append(ids, told{"Param id", ctx.Param("id")})
	case *ctxform.Field[record]:
		ids = append(ids, told{"GetRecordID", ctx.GetRecordID()}, told{"Param id", ctx.Param("id")})
	case *ctxform.SelectSearch:
		name := "id"
		if strings.Contains(ctx.Request.Pattern, "{line}") {
			name = "line"
		}
		// The address of a bulk action's form doesn't name the records.
		if !strings.Contains(ctx.Request.Pattern, "/bulk-actions/") {
			ids = append(ids, told{"Param " + name, ctx.Param(name)})
		}
	case *ctxtable.TableBulkAction[record]:
		for _, m := range ctx.Models {
			ids = append(ids, told{"Models", m.ID})
		}
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.told[name] = append(s.told[name], ids...)
}

// Data //

// selected is the ID of the record that a bulk action runs on.
const selected = "4"

// stock is the records of one place. Their names are its secret, each with the
// record's ID behind it, and the last one's ID is the secret itself.
type stock struct {
	driver.IDriver[record]
	site *site
	name string
}

func (s *site) stock(name string) *stock {
	rows := []record{{ID: secret(name), Name: "Last"}}
	for _, id := range []string{selected, "3", "2", "1"} {
		rows = append(rows, record{ID: id, Name: secret(name) + id, Status: "open", Document: storedFile})
	}
	slices.Reverse(rows)
	return &stock{slicedriver.New(&rows, nil), s, name}
}

func (d *stock) Query(ctx context.Context, query driver.Query) (*driver.Page[record], error) {
	d.site.note("listed", d.name)
	return d.IDriver.Query(ctx, query)
}

func (d *stock) FindByID(ctx context.Context, id string, relations ...string) (*record, error) {
	d.site.note("found", d.name)
	return d.IDriver.FindByID(ctx, id, relations...)
}

func (d *stock) Create(ctx context.Context, records ...*record) ([]*record, error) {
	d.site.note("wrote", d.name)
	return d.IDriver.Create(ctx, records...)
}

func (d *stock) Update(ctx context.Context, records ...*record) ([]*record, error) {
	d.site.note("wrote", d.name)
	return d.IDriver.Update(ctx, records...)
}

func (d *stock) Upsert(ctx context.Context, records ...*record) ([]*record, error) {
	d.site.note("wrote", d.name)
	return d.IDriver.Upsert(ctx, records...)
}

func (d *stock) Delete(ctx context.Context, records ...*record) error {
	d.site.note("wrote", d.name)
	return d.IDriver.Delete(ctx, records...)
}

const (
	storedFile  = "stored.txt"  // a record's
	pendingFile = "pending.txt" // uploaded, and not saved yet
)

// shelf is the files of one form.
type shelf struct {
	site *site
	name string
}

func (f shelf) Process(context.Context, []*files.FileMetadata, string, string) (string, error) {
	f.site.note("uploaded to", f.name)
	return pendingFile, nil
}

func (f shelf) MoveProcessed(context.Context, string, string, string) error {
	f.site.note("kept a file of", f.name)
	return nil
}

func (f shelf) Revert(context.Context, string, string, string) error {
	f.site.note("discarded a file of", f.name)
	return nil
}

func (f shelf) Load(w http.ResponseWriter, _ *http.Request, _, _ string) error {
	f.site.note("opened a file of", f.name)
	_, err := w.Write([]byte(secret(f.name)))
	return err
}

func (f shelf) Delete(context.Context, string, string) error {
	f.site.note("deleted a file of", f.name)
	return nil
}

func (f shelf) StatStorageFile(_ context.Context, id, _ string) (*files.FileReadData, error) {
	if id != storedFile {
		return nil, nil
	}
	return &files.FileReadData{Name: id, Size: 1}, nil
}

func (f shelf) ListStorageFiles(context.Context, string) (map[string]*files.FileReadData, error) {
	return map[string]*files.FileReadData{storedFile: {Name: storedFile, Size: 1}}, nil
}

func (f shelf) ListTempFiles(context.Context, string, string) (map[string]*files.FileReadData, error) {
	return map[string]*files.FileReadData{pendingFile: {Name: pendingFile, Size: 1}}, nil
}

// letters is the store of the notification centre. It notes whose
// notifications a request read or changed.
type letters struct {
	notification.PersistedStore[*notification.Record]
	site *site
}

func (l letters) did(what, userID string, err error) error {
	if err == nil {
		l.site.note(what, userID)
	}
	return err
}

func (l letters) Get(ctx context.Context, userID, id string) (*notification.Record, error) {
	found, err := l.PersistedStore.Get(ctx, userID, id)
	return found, l.did("found a letter of", userID, err)
}

func (l letters) MarkRead(ctx context.Context, userID, id string, at time.Time) error {
	return l.did("read a letter of", userID, l.PersistedStore.MarkRead(ctx, userID, id, at))
}

func (l letters) MarkAllRead(ctx context.Context, userID string, at time.Time) error {
	return l.did("read every letter of", userID, l.PersistedStore.MarkAllRead(ctx, userID, at))
}

func (l letters) Delete(ctx context.Context, userID, id string) error {
	return l.did("deleted a letter of", userID, l.PersistedStore.Delete(ctx, userID, id))
}

func (l letters) DeleteAll(ctx context.Context, userID string) error {
	return l.did("deleted every letter of", userID, l.PersistedStore.DeleteAll(ctx, userID))
}

// people finds the accounts that exist.
type people struct{ site *site }

func (p people) FindByID(_ context.Context, id string) (user.IUser, error) {
	p.site.mu.Lock()
	defer p.site.mu.Unlock()
	if found := account(id); found == grace || found == ada && !p.site.gone {
		return found, nil
	}
	return nil, nil
}

func (p people) FindByIdentifier(_ context.Context, identifier string) (user.IUser, error) {
	p.site.note("looked up", identifier)
	return nil, nil
}

// Forms and tables //

// form is a form with a field of every kind that sends requests of its own.
// It edits the record its route names, or starts a new one.
func (s *site) form(name string, edits bool) *form.FormDefinitionResolvable[record] {
	operation := "create"
	if edits {
		operation = "edit"
	}
	return form.New[record](s.stock(name)).ID(dashed(name)).Operation(operation).
		Schema(s.text(name, edits), s.owner(name), s.document(name)).
		Action(func(ctx *ctxform.FormSubmit[record]) error {
			s.note("submitted", strings.TrimSpace(name+" "+ctx.GetRecordID()))
			return nil
		})
}

// text shows the form's secret: the record's name, or the one a new record
// starts with.
func (s *site) text(name string, edits bool) field.IFormFieldResolvable[record] {
	text := fields.NewInput[record]("Name").Live()
	if !edits {
		text.DefaultValue(secret(name))
	}
	return text
}

func (s *site) owner(name string) field.IFormFieldResolvable[record] {
	return fields.NewSelect[record]("Owner").
		SearchResultsUsing(func(ctx *ctxform.SelectSearch) ([]collections.Pair[string, string], error) {
			s.tell(name, ctx)
			s.note("searched", name)
			return []collections.Pair[string, string]{{Key: "1", Value: secret(name)}}, nil
		})
}

func (s *site) document(name string) field.IFormFieldResolvable[record] {
	return fields.NewFileUpload[record]("Document", shelf{s, name}).Path("documents")
}

// list is a table with a column edited in place, and bulk actions.
func (s *site) list(name string) *table.TableDefinition[record] {
	status := name + " status"
	s.checks[status] = denied
	column := columns.NewSelect[record]("Status").
		Options([]collections.Pair[string, string]{{Key: "open", Value: "Open"}, {Key: "closed", Value: "Closed"}}).
		AuthorizeUsing(func(ctx *ctxtable.InlineEdit[record]) bool { return !s.refuses(status, ctx) }).
		UpdateUsing(func(_ string, ctx *ctxtable.InlineEdit[record]) error {
			s.tell(status, ctx)
			s.note("ran", status)
			return nil
		}).
		FieldHiddenFn(hide[*ctxform.Field[record]](s, status+" hidden")).
		DisabledFn(hide[*ctxform.Field[record]](s, status+" disabled")).
		ReadOnlyFn(hide[*ctxform.Field[record]](s, status+" read-only")).
		ExcludeFn(hide[*ctxdriver.Column](s, status+" excluded"))
	s.checks[status+" excluded"] = absent
	return table.New[record](s.stock(name)).ID(dashed(name)).
		Columns(columns.NewText[record]("Name"), column).
		BulkActions(
			runs(s, name+" bulk", tableactions.NewBulkAction[record]("bulk")),
			opensForm(s, name+" bulk form", tableactions.NewBulkAction[record]("bulk-form"), false),
		)
}

// table is a list with an action of every kind, each with a callback and with
// a modal form.
func (s *site) table(name string, clickOpensForm bool) *table.TableDefinition[record] {
	menu := name + " menu"
	t := s.list(name).
		HeaderActions(
			runs(s, name+" header", tableactions.NewHeaderAction[record]("header")),
			opensForm(s, name+" header form", tableactions.NewHeaderAction[record]("header-form"), false),
		).
		RowActions(
			runs(s, name+" row", tableactions.NewRowAction[record]("row")),
			opensForm(s, name+" row form", tableactions.NewRowAction[record]("row-form"), true),
		).
		GroupedActions(tableactions.NewRowGroupedActions[record]().
			TriggerDisabledFn(hide[*ctxtable.TableRowAction[record]](s, name+" row menu")).
			MenuActions(
				menuRuns(s, menu, tableactions.NewMenuAction[record]("menu")),
				menuOpensForm(s, menu+" form", tableactions.NewMenuAction[record]("menu-form"), true),
				menuChecks(s, menu+" more", tableactions.NewMenuAction[record]("more")).Submenu(
					menuRuns(s, menu+" more item", tableactions.NewMenuAction[record]("item")),
					menuOpensForm(s, menu+" more item form", tableactions.NewMenuAction[record]("item-form"), true),
				),
			))
	click, doubleClick := name+" click", name+" double click"
	ran := func(what string) func(*ctxtable.TableRowAction[record]) error {
		return func(ctx *ctxtable.TableRowAction[record]) error {
			s.tell(what, ctx)
			s.note("ran", what)
			return nil
		}
	}
	if clickOpensForm {
		t.ClickModalForm(s.form(click, true)).DoubleClick(ran(doubleClick))
	} else {
		t.Click(ran(click)).DoubleClickModalForm(s.form(doubleClick, true))
	}
	return t.
		ClickHiddenFn(hide[*ctxtable.TableRowAction[record]](s, click)).
		DoubleClickHiddenFn(hide[*ctxtable.TableRowAction[record]](s, doubleClick))
}

// Actions //

// checks gives an action its three checks: name, name hidden and name disabled.
func checks[R, B ctxbase.CustomContext, T core.Model](s *site, name string, a *actions.ActionResolvable[R, B, T]) *actions.ActionResolvable[R, B, T] {
	return a.Label(name).
		Authorize(authorize[R](s, name)).
		HiddenFn(hide[B](s, name+" hidden")).
		DisabledFn(hide[B](s, name+" disabled"))
}

func runs[R, B ctxbase.CustomContext, T core.Model](s *site, name string, a *actions.ActionResolvable[R, B, T]) *actions.ActionResolvable[R, B, T] {
	return checks(s, name, a).Callback(func(ctx R) error {
		s.tell(name, ctx)
		s.note("ran", name)
		return nil
	})
}

func opensForm[R, B ctxbase.CustomContext, T core.Model](s *site, name string, a *actions.ActionResolvable[R, B, T], edits bool) *actions.ActionResolvable[R, B, T] {
	return checks(s, name, a).ModalForm(s.form(name, edits))
}

func menuChecks[C ctxbase.CustomContext, T core.Model](s *site, name string, a *actions.MenuActionResolvable[C, T]) *actions.MenuActionResolvable[C, T] {
	return a.Label(name).
		Authorize(authorize[C](s, name)).
		HiddenFn(hide[C](s, name+" hidden")).
		DisabledFn(hide[C](s, name+" disabled"))
}

func menuRuns[C ctxbase.CustomContext, T core.Model](s *site, name string, a *actions.MenuActionResolvable[C, T]) *actions.MenuActionResolvable[C, T] {
	return menuChecks(s, name, a).Callback(func(ctx C) error {
		s.tell(name, ctx)
		s.note("ran", name)
		return nil
	})
}

func menuOpensForm[C ctxbase.CustomContext, T core.Model](s *site, name string, a *actions.MenuActionResolvable[C, T], edits bool) *actions.MenuActionResolvable[C, T] {
	return menuChecks(s, name, a).ModalForm(s.form(name, edits))
}

// Widgets //

func (s *site) numbers(name string) widget.IWidgetResolvable {
	return stats.New("numbers").Stats(stats.NewStat("count").Title(secret(name))).
		HiddenFn(hide[*ctxwidget.Widget](s, name))
}

func (s *site) chart(name string) widget.IWidgetResolvable {
	return chart.New[*ctxwidget.Widget]("chart").Label(secret(name)).ChartData(map[string]any{"title": secret(name)}).
		HiddenFn(hide[*ctxwidget.Widget](s, name))
}

func (s *site) tableWidget(name string, clickOpensForm bool) widget.IWidgetResolvable {
	return tablewidget.New[record]("rows", s.table(name, clickOpensForm)).
		HiddenFn(hide[*ctxwidget.Widget](s, name))
}

func (s *site) formWidget(name string, edits bool) widget.IWidgetResolvable {
	return formwidget.New[record]("note", s.form(name, edits)).
		HiddenFn(hide[*ctxwidget.Widget](s, name))
}

// Pages //

// page is a small page: text, a widget and a header action.
func (s *site) page(name, slug string) *pages.CustomPanelPage {
	return pages.NewCustomPanelPage(title(name), slug).
		Content(templ.Raw(secret(name))).
		Authorize(authorize[*ctxpanel.PanelPage](s, name)).
		HeaderWidgets(s.numbers(name + " numbers")).
		HeaderActions(runs(s, name+" action", page.NewHeaderAction[any]("action")))
}

// feed adds a route of the app's own to a page.
func (s *site) feed(name string) func(wrapper.IMux) {
	return func(mux wrapper.IMux) {
		mux.HandleFunc("GET /feed", func(w http.ResponseWriter, _ *http.Request) {
			s.note("ran", name+" feed")
			_, _ = w.Write([]byte(secret(name + " feed")))
		})
	}
}

// reports is a resource with a page of each type. Every page has widgets,
// header actions, a sub-page, nested pages and a route of its own.
func (s *site) reports() *resource.BaseResource[record] {
	list := pages.NewPanelTablePage(title("report list"), "", s.table("report list", false)).
		Authorize(authorize[*ctxpanel.PanelPage](s, "report list")).
		HeaderWidgets(s.numbers("report list numbers")).
		FooterWidgets(s.chart("report list chart")).
		HeaderActions(
			runs(s, "report list action", page.NewHeaderAction[record]("action")),
			opensForm(s, "report list action form", page.NewHeaderAction[record]("action-form"), false),
		).
		CustomRoutes(s.feed("report list")).
		SubPages(s.page("report list tab", "/tab")).
		NestedPages("nested", s.page("report list nested", "/page"))

	create := pages.NewPanelFormPage(title("new report"), "/new", s.form("new report", false)).
		Authorize(authorize[*ctxpanel.PanelPage](s, "new report")).
		HeaderWidgets(s.chart("new report chart")).
		FooterWidgets(s.formWidget("new report note", false)).
		HeaderActions(
			runs(s, "new report action", page.NewHeaderAction[record]("action")),
			opensForm(s, "new report action form", page.NewHeaderAction[record]("action-form"), false),
		).
		CustomRoutes(s.feed("new report")).
		SubPages(s.page("new report tab", "/tab")).
		NestedPages("nested", s.page("new report nested", "/page"))

	// A record page under a record page, each with a parameter of its own.
	line := pages.NewPanelFormRecordPage(title("report line"), "/{id}/edit", s.form("report line", true)).
		RecordParam("line").
		Authorize(authorize[*ctxpanel.PanelPageRecord[record]](s, "report line")).
		FooterWidgets(s.formWidget("report line note", true)).
		HeaderActions(
			runs(s, "report line action", page.NewHeaderRecordAction[record]("action")),
			opensForm(s, "report line action form", page.NewHeaderRecordAction[record]("action-form"), true),
		).
		CustomRoutes(s.feed("report line")).
		SubPages(s.page("report line tab", "/tab")).
		NestedPages("nested", s.page("report line nested", "/page"))
	edit := pages.NewPanelFormRecordPage(title("report"), "/{id}/edit", s.form("report", true)).
		Authorize(authorize[*ctxpanel.PanelPageRecord[record]](s, "report")).
		HeaderWidgets(s.tableWidget("report rows", true)).
		FooterWidgets(s.formWidget("report note", true)).
		HeaderActions(
			runs(s, "report action", page.NewHeaderRecordAction[record]("action")),
			opensForm(s, "report action form", page.NewHeaderRecordAction[record]("action-form"), true),
		).
		CustomRoutes(s.feed("report")).
		SubPages(s.page("report tab", "/tab")).
		NestedPages("lines", line)

	guide := pages.NewCustomPanelPage(title("guide"), "/guide").
		Content(templ.Raw(secret("guide"))).
		Authorize(authorize[*ctxpanel.PanelPage](s, "guide")).
		HeaderWidgets(s.formWidget("guide note", false)).
		FooterWidgets(s.tableWidget("guide rows", false)).
		HeaderActions(
			runs(s, "guide action", page.NewHeaderAction[any]("action")),
			opensForm(s, "guide action form", page.NewHeaderAction[any]("action-form"), false),
		).
		CustomRoutes(s.feed("guide")).
		SubPages(s.page("guide tab", "/tab")).
		NestedPages("nested", s.page("guide nested", "/page"))

	return resource.New[record]("Reports").
		Authorize(authorize[*ctxpanel.PanelPage](s, "reports")).
		Pages(list, create, edit, guide)
}

// settings is a navigation group with a group in it, and pages that need no
// sign-in beside one that does.
func (s *site) settings() *pages.PanelNavGroup {
	return pages.NewPanelNavGroup("Settings").Slug("settings").
		Authorize(authorize[*ctxpanel.PanelPage](s, "settings")).
		Children(
			s.page("profile", "/profile"),
			pages.NewPanelNavGroup("Billing").Slug("billing").
				Authorize(authorize[*ctxpanel.PanelPage](s, "billing")).
				Children(s.page("invoices", "/invoices")),
			// A page for everyone, with one that needs the sign-in under it.
			s.page("status", "/status").SkipAuth().
				NestedPages("nested", s.page("status history", "/history")),
			// And the other way around.
			s.page("terms", "/terms").
				NestedPages("nested", s.page("terms summary", "/summary").SkipAuth().SkipPanel()),
		)
}

// standalone are the pages without navigation: a form and a table.
func (s *site) standalone(name, slug string, clickOpensForm bool) (*pages.FormPage[record], *pages.TablePage[record]) {
	return pages.NewStandaloneFormPage(title(name+" form"), slug+"-form", s.form(name+" form", false)).
			Authorize(authorize[*ctxpanel.PanelPage](s, name+" form")).
			CustomRoutes(s.feed(name + " form")),
		pages.NewStandaloneTablePage(title(name+" table"), slug+"-table", s.table(name+" table", clickOpensForm)).
			Authorize(authorize[*ctxpanel.PanelPage](s, name+" table"))
}

// The app //

// theSite is the one app of the tests: notification actions and assets are
// registered for the whole process.
var theSite = sync.OnceValue(newSite)

func newSite() *site {
	s := &site{
		mux:    http.NewServeMux(),
		calls:  map[string]bool{},
		checks: map[string]refusal{},
		places: map[string]row{},
		barred: map[string]bool{},
		told:   map[string][]told{},

		sessions: map[account][]*http.Cookie{},
	}
	s.guard = sessionguard.New(people{s})
	s.config = apptest.Keyed(config.New())
	s.config.AppEnv = config.EnvTest
	s.config.Guard = s.guard
	s.config.EnableInternalLogging = false // every refusal would be logged
	app, err := iridium.NewApp(s.config)
	if err != nil {
		panic(err)
	}
	s.app = app

	assets := fstest.MapFS{"icon.svg": {Data: []byte("<svg/>")}, "app.css": {Data: []byte("a{}")}, "app.js": {Data: []byte(";")}}
	asset.Favicon(assets, "icon.svg")
	asset.Register(asset.CSS("route-access", assets, "app.css"))
	asset.File("/app.js", assets, "app.js")

	approve := notification.NewAction("approve", func(*ctxnotification.Action[string]) error {
		s.note("ran", "approve")
		return nil
	})
	s.approve = notification.Register(checks(s, "approve", approve))

	contact, catalogue := s.standalone("public", "/public", false)
	app.ObserveRoutes(s.observe).
		PersistedNotifications(notification.NewPersistedCentre(
			letters{slicestore.New(&s.inbox, nil), s},
			func() *notification.Record { return &notification.Record{} },
		)).
		RegisterPanels(s.panel()).
		RegisterStandalonePages(contact, catalogue).
		Initialize(s.mux)

	for _, r := range everyRoute() {
		if r.place != "" {
			s.places[dashed(r.place)] = r
		}
	}
	return s
}

func (s *site) panel() *panel.Panel {
	feedback, directory := s.standalone("staff", "/staff", true)
	return panel.New(s.mux).ID("admin").Path("admin").
		// CSRF is left out: it refuses with 403 too, and a route that forgot
		// its check would look refused. ErrorPages puts a page in place of a
		// refusal's text, which names the check.
		Middleware(middleware.Recovery, middleware.SecurityHeaders).
		PanelMiddleware(middleware.Spa).
		AuthMiddleware(middleware.RequireUserAccount, s.gate(panelCheck)).
		NavTopCallback(func(ctx *ctxaction.Action) error {
			s.note("ran", "logo")
			notification.New("Hello").Actions(notification.Invoke(s.approve, "")).Send(ctx)
			return nil
		}).
		HeaderActions(
			runs(s, "panel action", panel.NewHeaderAction("action")),
			opensForm(s, "panel action form", panel.NewHeaderAction("action-form"), false),
		).
		UserMenu(panel.NewUserMenu().Actions(
			menuRuns(s, "user menu", panel.NewMenuAction("menu")),
			menuOpensForm(s, "user menu form", panel.NewMenuAction("menu-form"), false),
			menuChecks(s, "user menu more", panel.NewMenuAction("more")).Submenu(
				menuRuns(s, "user menu more item", panel.NewMenuAction("item")),
				menuOpensForm(s, "user menu more item form", panel.NewMenuAction("item-form"), false),
			),
		)).
		StandalonePages(example.UserLoginPage(), feedback, directory).
		PanelItems(
			s.reports(), s.settings(),
			s.page("sign-in help", "/login/help"),
			s.page("password reset", "/login/reset").SkipAuth(),
		)
}
