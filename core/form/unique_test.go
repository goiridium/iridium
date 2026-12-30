package form_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxform"
	irdriver "github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/i18n"
	"github.com/goiridium/iridium/network/wrapper"
)

type memberSkill struct {
	ID       uint
	MemberID uint
	Name     string
}

type member struct {
	ID       uint
	Email    string
	Badge    int
	Nickname string
	Team     string
	Skills   []memberSkill `gorm:"foreignKey:MemberID"`
	// Repeated is asked for in the form and never stored.
	Repeated string `gorm:"-"`
}

func members() []member {
	return []member{
		{ID: 1, Email: "ada@example.com", Badge: 7, Team: "red"},
		{ID: 2, Email: "grace@example.com", Badge: 8, Team: "red"},
		{ID: 3, Team: "red"},
		{ID: 4, Email: "hidden@example.com", Badge: 9, Team: "blue"},
	}
}

// memberStore is a driver of the red team's members, and the emails of every
// member it stores.
type memberStore struct {
	driver irdriver.IDriver[member]
	emails func() []string
}

// memberStores hold members() in the slice driver and in SQLite. Their filter
// on Email matches part of the text, as a table's does.
func memberStores(t *testing.T) map[string]memberStore {
	t.Helper()
	rows := members()
	slice := slicedriver.New(&rows, nil).
		WithFilter("Email", func(m *member, f irdriver.Filter) bool { return strings.Contains(m.Email, f.Get()) }).
		WithGlobalQuery(func(row func(int) *member, n int) []int {
			var red []int
			for i := range n {
				if row(i).Team == "red" {
					red = append(red, i)
				}
			}
			return red
		})
	db := memberDB(t)
	return map[string]memberStore{
		"slice driver": {driver: slice, emails: func() []string {
			var emails []string
			for _, m := range rows {
				emails = append(emails, m.Email)
			}
			return emails
		}},
		"GORM driver with SQLite": {
			driver: gormdriver.New[member](db).
				WithFilter("Email", func(q *gorm.DB, f irdriver.Filter) *gorm.DB { return q.Where("email LIKE ?", "%"+f.Get()+"%") }).
				WithGlobalQuery(func(q *gorm.DB) *gorm.DB { return q.Where("team = ?", "red") }),
			emails: func() []string {
				var emails []string
				if err := db.Model(&member{}).Order("id").Pluck("email", &emails).Error; err != nil {
					t.Fatal(err)
				}
				return emails
			},
		},
	}
}

func memberDB(t *testing.T) *gorm.DB {
	t.Helper()
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: gormlogger.Default.LogMode(gormlogger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	if sqlDB, err := db.DB(); err == nil {
		sqlDB.SetMaxOpenConns(1)
	}
	if err := db.AutoMigrate(&member{}, &memberSkill{}); err != nil {
		t.Fatal(err)
	}
	rows := members()
	if err := db.Create(&rows).Error; err != nil {
		t.Fatal(err)
	}
	return db
}

// memberForm is a member's form, open in a browser.
type memberForm struct {
	t       *testing.T
	mux     *http.ServeMux
	route   string
	body    string
	cookies []*http.Cookie
}

func openMember(t *testing.T, path, route string, definition *form.FormDefinitionResolvable[member], schema ...field.IFormFieldResolvable[member]) *memberForm {
	t.Helper()
	configureStatefulForms(t)
	batch.RegisterUserType[member]()
	viewdefaults.RegisterDefaultViews()
	if schema == nil {
		schema = []field.IFormFieldResolvable[member]{
			layout.NewCard[member]("Member").Schema(
				fields.NewInput[member]("Email").Unique().Live(),
				fields.NewInput[member]("Badge").Integer().Unique(),
				fields.NewInput[member]("Nickname").Live(),
			),
		}
	}
	f := &memberForm{t: t, mux: http.NewServeMux(), route: route + "/form"}
	definition.ID("member").RerenderAfterSubmit().Schema(schema...)
	form.RegisterRoutes(form.NewFormResolvable(path, definition), wrapper.NewGeneralMux(f.mux))
	f.body, f.cookies = fillForm(t, f.mux, f.route)
	return f
}

// send posts the form with changes to one of its routes: "/live", "/action", or
// "" for a refresh.
func (f *memberForm) send(to string, changes url.Values) *httptest.ResponseRecorder {
	f.t.Helper()
	answer := browserSubmit(f.t, f.mux, f.route+to+"?feid=member", strings.TrimSuffix(f.route, "/form"), f.body, f.cookies, changes)
	if answer.Code == http.StatusOK || answer.Code == http.StatusUnprocessableEntity {
		f.body, f.cookies = answer.Body.String(), keepCookies(f.cookies, answer)
	}
	return answer
}

// taken are the names of the fields shown as taken.
func (f *memberForm) taken() []string {
	f.t.Helper()
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(f.body))
	if err != nil {
		f.t.Fatal(err)
	}
	names := []string{}
	doc.Find(`[aria-invalid="true"]`).Each(func(_ int, control *goquery.Selection) {
		message := doc.Find("#" + control.AttrOr("aria-describedby", "none")).Text()
		if strings.TrimSpace(message) != i18n.T("validation.unique") {
			f.t.Errorf("%s shows the error %q", control.AttrOr("name", ""), message)
		}
		names = append(names, control.AttrOr("name", ""))
	})
	return names
}

func TestUniqueRefusesAValueAnotherRecordHas(t *testing.T) {
	for _, tc := range []struct {
		name    string
		create  bool
		changes url.Values
		taken   []string
	}{
		{"a new record with another's value", true, url.Values{"Email": {"ada@example.com"}, "Badge": {"1"}}, []string{"Email"}},
		{"a number, whatever its text", true, url.Values{"Badge": {"07"}}, []string{"Badge"}},
		{"a part of another's value", true, url.Values{"Email": {"ada"}, "Badge": {"1"}}, nil},
		{"another's value in upper case", true, url.Values{"Email": {"ADA@EXAMPLE.COM"}, "Badge": {"1"}}, nil},
		{"the empty value another has too", true, url.Values{"Nickname": {"Nobody"}, "Badge": {"1"}}, nil},
		{"the value of a record the driver leaves out", true, url.Values{"Email": {"hidden@example.com"}, "Badge": {"1"}}, nil},
		{"a record's own values", false, url.Values{"Nickname": {"Countess"}}, nil},
		{"a record's value changed to another's", false, url.Values{"Email": {"grace@example.com"}}, []string{"Email"}},
	} {
		for driver, store := range memberStores(t) {
			t.Run(tc.name+"/"+driver, func(t *testing.T) {
				var f *memberForm
				if tc.create {
					f = openMember(t, "members/create", "/members/create", form.New(store.driver).Operation("create"))
				} else {
					f = openMember(t, "members/{id}", "/members/1", form.New(store.driver).Operation("edit"))
				}
				before := store.emails()
				status := http.StatusOK
				if tc.taken != nil {
					status = http.StatusUnprocessableEntity
				}
				if answer := f.send("/action", tc.changes); answer.Code != status {
					t.Fatalf("the save answered %d, want %d", answer.Code, status)
				}
				if got := f.taken(); !slices.Equal(got, tc.taken) {
					t.Errorf("shown as taken: %q, want %q", got, tc.taken)
				}
				saved := len(store.emails()) != len(before)
				if want := tc.create && tc.taken == nil; saved != want {
					t.Errorf("a record was created: %v, want %v", saved, want)
				}
				if !tc.create && !slices.Equal(store.emails(), before) {
					t.Errorf("the emails stored are %q, were %q", store.emails(), before)
				}
			})
		}
	}
}

// askedDriver notes each value it is asked to look for.
type askedDriver struct {
	irdriver.IDriver[member]
	asked []string
	err   error
}

func (d *askedDriver) Query(ctx context.Context, query irdriver.Query) (*irdriver.Page[member], error) {
	for _, filter := range query.Filters {
		d.asked = append(d.asked, filter.Get())
	}
	if d.err != nil {
		return nil, d.err
	}
	return d.IDriver.Query(ctx, query)
}

func (d *askedDriver) expect(t *testing.T, when string, want ...string) {
	t.Helper()
	if !slices.Equal(d.asked, want) {
		t.Errorf("%s, the driver was asked for %q, want %q", when, d.asked, want)
	}
	d.asked = nil
}

// A live update checks each field the person has edited, whichever changed. The
// driver is asked about a value once, and the answer stays with it. A save asks
// again: somebody may have taken the value since.
func TestUniqueAsksOncePerValueAndOnEverySave(t *testing.T) {
	rows := members()
	d := &askedDriver{IDriver: slicedriver.New(&rows, nil)}
	f := openMember(t, "members/{id}", "/members/1", form.New[member](d).Operation("edit"),
		fields.NewInput[member]("Email").Unique().Live(),
		fields.NewInput[member]("Nickname").Live(),
	)
	expect := func(when string, taken []string, asked ...string) {
		t.Helper()
		d.expect(t, when, asked...)
		if got := f.taken(); !slices.Equal(got, taken) {
			t.Errorf("%s, shown as taken: %q, want %q", when, got, taken)
		}
	}
	expect("when the form opens", nil)
	f.send("/live", url.Values{"Nickname": {"Countess"}})
	expect("after a live update of Nickname", nil)

	f.send("/live", url.Values{"Email": {"grace@example.com"}})
	expect("after another's email is typed", []string{"Email"}, "grace@example.com")
	f.send("/live", url.Values{"Nickname": {"Lovelace"}})
	expect("after Nickname changes again", []string{"Email"})
	f.send("", nil)
	expect("after a refresh", []string{"Email"})

	f.send("/live", url.Values{"Email": {"lovelace@example.com"}})
	expect("after a free email is typed", nil, "lovelace@example.com")
	f.send("/live", url.Values{"Nickname": {"Ada"}})
	expect("after Nickname changes once more", nil)

	rows = append(rows, member{ID: 5, Email: "lovelace@example.com"})
	if answer := f.send("/action", nil); answer.Code != http.StatusUnprocessableEntity || rows[0].Email != "ada@example.com" {
		t.Errorf("the save of a value taken since answered %d and stored %q", answer.Code, rows[0].Email)
	}
	expect("after the save", []string{"Email"}, "lovelace@example.com")
	f.send("/live", url.Values{"Nickname": {"Lovelace"}})
	expect("after a live update that follows the save", []string{"Email"})
}

// ctx.Get checks the field it reads. A field shown by another's value asked the
// driver about that value for every request.
func TestReadingAUniqueFieldAsksOncePerValue(t *testing.T) {
	rows := members()
	d := &askedDriver{IDriver: slicedriver.New(&rows, nil)}
	f := openMember(t, "members/{id}", "/members/1", form.New[member](d).Operation("edit"),
		fields.NewInput[member]("Email").Unique(),
		fields.NewInput[member]("Nickname").Live(),
		fields.NewInput[member]("Team").HiddenFn(func(ctx *ctxform.Field[member]) (bool, error) {
			email, err := ctx.Get("Email")
			return email == "", err
		}),
	)
	d.expect(t, "when the form opens", "ada@example.com")
	f.send("/live", url.Values{"Nickname": {"Countess"}})
	f.send("/live", url.Values{"Nickname": {"Lovelace"}})
	d.expect(t, "after two live updates of Nickname")
}

// A form that edits the record its FillModel loads, a profile page's, has no ID
// in its route: the record it loaded is still its own. One that creates from a
// record, to duplicate it, has none of its own.
func TestUniqueLeavesOutTheRecordAFormLoaded(t *testing.T) {
	for _, tc := range []struct {
		operation string
		status    int
		taken     []string
	}{
		{"", http.StatusOK, nil},
		{"create", http.StatusUnprocessableEntity, []string{"Email"}},
	} {
		t.Run("operation "+tc.operation, func(t *testing.T) {
			rows := members()
			definition := form.New[member](slicedriver.New(&rows, nil)).
				FillModel(func(*ctxform.FormSubmit[member]) (*member, error) { return &rows[0], nil }).
				Action(func(*ctxform.FormSubmit[member]) error { return nil })
			if tc.operation != "" {
				definition.Operation(tc.operation)
			}
			f := openMember(t, "profile", "/profile", definition, fields.NewInput[member]("Email").Unique())
			if answer := f.send("/action", nil); answer.Code != tc.status {
				t.Errorf("the save answered %d, want %d", answer.Code, tc.status)
			}
			if got := f.taken(); !slices.Equal(got, tc.taken) {
				t.Errorf("shown as taken: %q, want %q", got, tc.taken)
			}
		})
	}
}

// A value the driver can't look for is not known to be free: the save fails,
// with the driver's error in the log and the general message for the user.
func TestASaveFailsWhenTheDriverCantLookForAUniqueValue(t *testing.T) {
	rows := members()
	d := &askedDriver{IDriver: slicedriver.New(&rows, nil), err: errors.New("the database is gone")}
	f := openMember(t, "members/{id}", "/members/1", form.New[member](d).Operation("edit"), fields.NewInput[member]("Email").Unique())
	logged := recordErrorLines(t)
	answer := f.send("/action", url.Values{"Email": {"lovelace@example.com"}})
	if shown := answer.Body.String(); answer.Code != http.StatusInternalServerError || strings.Contains(shown, "database") || rows[0].Email != "ada@example.com" {
		t.Errorf("the save answered %d with %q and stored %q", answer.Code, shown, rows[0].Email)
	}
	if len(logged.lines) != 1 || !strings.Contains(logged.lines[0], "Email.Unique: the database is gone") {
		t.Errorf("logged at error level: %q, want one line naming the field and the driver's error", logged.lines)
	}
}

func TestAUniqueFieldItsFormCantCheckStopsTheApp(t *testing.T) {
	rows := members()
	slice := slicedriver.New(&rows, nil)
	for name, tc := range map[string]struct {
		driver irdriver.IDriver[member]
		field  field.IFormFieldResolvable[member]
		want   string
	}{
		"on a relation":            {slice, fields.NewInput[member]("Skills.Name").Unique(), `form field "Skills.Name" can't be Unique: form_test.member has no field of that name`},
		"of the form alone":        {slice, fields.NewInput[member]("Invitation").Unique(), `form field "Invitation" can't be Unique: form_test.member has no field of that name`},
		"without a column":         {gormdriver.New[member](memberDB(t)), fields.NewInput[member]("Repeated").Unique(), `form field "Repeated" can't be Unique: gormdriver: member has no column for the field Repeated`},
		"in a repeater's rows":     {slice, repeater.NewRepeater[member]("Skills").Schema(fields.NewInput[member]("Name").Unique()), `form field "Name" can't be Unique: a repeater's rows are not records`},
		"holding several values":   {slice, fields.NewSelect[member]("Email").Multiple().Unique(), `form field "Email" can't be Unique: it holds several values`},
		"on a list":                {slice, layout.NewCard[member]("Member").Schema(fields.NewInput[member]("Skills").Unique()), `form field "Skills" can't be Unique: form_test.member.Skills is []form_test.memberSkill`},
		"of a form with no driver": {nil, fields.NewInput[member]("Email").Unique(), `form field "Email" can't be Unique: the form has no driver`},
	} {
		t.Run(name, func(t *testing.T) {
			defer func() {
				if got, _ := recover().(string); !strings.Contains(got, tc.want) {
					t.Errorf("registering the form panicked with %q, want %q", got, tc.want)
				}
			}()
			form.RegisterRoutes(form.NewFormResolvable("members/create", form.New(tc.driver).Schema(tc.field)), wrapper.NewGeneralMux(http.NewServeMux()))
		})
	}
}
