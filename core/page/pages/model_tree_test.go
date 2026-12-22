package pages_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
	"gorm.io/gorm/logger"

	"github.com/goiridium/iridium/bootstrap/batch"
	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxdriver"
	"github.com/goiridium/iridium/core/driver"
	"github.com/goiridium/iridium/core/driver/gormdriver"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/field/display"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/network/wrapper"
)

// category leads back to itself both ways: it belongs to a parent, and has
// children.
type category struct {
	ID       uint
	Name     string
	ParentID *uint
	Parent   *category
	Children []*category `gorm:"foreignKey:ParentID"`
}

func (c category) GetID() string {
	if c.ID == 0 {
		return ""
	}
	return strconv.FormatUint(uint64(c.ID), 10)
}

// categoryPages serves a table of d's categories, and a page to edit and one to
// view each. All show a category's parent and children. It returns what the
// app's reporter is told of, too.
func categoryPages(t *testing.T, d driver.IDriver[category]) (http.Handler, *[]error) {
	t.Helper()
	defaults.RegisterDefaultViews()
	configureFormState(t)
	batch.RegisterUserType[category]()
	reported := &[]error{}
	apptest.Config().ErrorReporter = func(_ *http.Request, err error) { *reported = append(*reported, err) }
	mux := http.NewServeMux()
	for _, page := range []interface {
		CompileRoute(string)
		RegisterRoutes(wrapper.IMux)
	}{
		pages.NewPanelTablePage("Categories", "/categories", table.New(d).ID("categories").Columns(
			columns.NewText[category]("Name"),
			columns.NewText[category]("Parent.Name"),
			columns.NewText[category]("Below").Relationship("Children").StateFn(func(_ string, ctx *ctxdriver.TableCell[category]) (string, error) {
				return fmt.Sprintf("%d below %s", len(ctx.Model.Children), ctx.Model.Name), nil
			}),
		)),
		pages.NewPanelFormRecordPage("Edit", "/categories/{id}/edit", form.New(d).Schema(
			fields.NewInput[category]("Name").Required(),
			fields.NewInput[category]("Parent.Name"),
			repeater.NewRepeater[category]("Children").Schema(fields.NewInput[category]("Name")),
		)).Operation(enum.FormOperationEdit.String()),
		pages.NewPanelFormRecordPage("View", "/categories/{id}/view", form.New(d).Disabled().Schema(
			display.NewText[category]("Name"),
			display.NewText[category]("Parent.Name"),
			display.NewRepeater[category]("Children").Schema(display.NewText[category]("Name")),
		)).Operation(enum.FormOperationView.String()),
	} {
		page.CompileRoute("")
		page.RegisterRoutes(wrapper.NewGeneralMux(mux))
	}
	return mux, reported
}

// categoryStores are the drivers that hold Food, Fruit below it, Apples and
// Pears below that, and Cider below Apples, each with a way to read back the
// names of Fruit, its parent and its children.
func categoryStores(t *testing.T) map[string]struct {
	driver driver.IDriver[category]
	names  func() []string
} {
	t.Helper()
	food, fruit, apples := uint(1), uint(2), uint(3)
	stored := func() []category {
		return []category{
			{ID: food, Name: "Food"}, {ID: fruit, Name: "Fruit", ParentID: &food},
			{ID: apples, Name: "Apples", ParentID: &fruit}, {ID: 4, Name: "Pears", ParentID: &fruit},
			{ID: 5, Name: "Cider", ParentID: &apples},
		}
	}

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{Logger: logger.Default.LogMode(logger.Silent)})
	if err != nil {
		t.Fatal(err)
	}
	if err := db.AutoMigrate(&category{}); err != nil {
		t.Fatal(err)
	}
	created := stored()
	if err := db.Create(&created).Error; err != nil {
		t.Fatal(err)
	}

	// The slice's records hold their relations as an app would load them: a
	// record of its own for each, one step up and one down.
	rows := stored()
	for i := range rows {
		for _, other := range stored() {
			if rows[i].ParentID != nil && *rows[i].ParentID == other.ID {
				rows[i].Parent = &other
			}
			if other.ParentID != nil && *other.ParentID == rows[i].ID {
				rows[i].Children = append(rows[i].Children, &other)
			}
		}
	}

	type store = struct {
		driver driver.IDriver[category]
		names  func() []string
	}
	return map[string]store{
		"slice driver": {slicedriver.New(&rows, nil), func() []string {
			names := []string{rows[1].Name}
			if rows[1].Parent != nil {
				names = append(names, rows[1].Parent.Name)
			}
			for _, child := range rows[1].Children {
				names = append(names, child.Name)
			}
			return names
		}},
		"GORM driver with SQLite": {gormdriver.New[category](db), func() []string {
			var fruit category
			if err := db.Preload("Parent").Preload("Children", func(q *gorm.DB) *gorm.DB { return q.Order("id") }).First(&fruit, 2).Error; err != nil {
				t.Fatal(err)
			}
			var cider category
			if err := db.First(&cider, 5).Error; err != nil || cider.ParentID == nil || *cider.ParentID != apples {
				t.Errorf("what is below a child is now %+v (%v), want it where it was", cider, err)
			}
			names := []string{fruit.Name}
			if fruit.Parent != nil {
				names = append(names, fruit.Parent.Name)
			}
			for _, child := range fruit.Children {
				names = append(names, child.Name)
			}
			return names
		}},
	}
}

// A model whose type leads back to itself, such as a tree's record with its
// parent and its children, stopped the app as it started. It shows in a table,
// a view page and an edit form like any other, which saves it with them.
func TestATreesRecordsOnATableAndItsPages(t *testing.T) {
	for name, store := range categoryStores(t) {
		t.Run(name, func(t *testing.T) {
			app, reported := categoryPages(t, store.driver)
			var cookies []*http.Cookie
			get := func(target string) *goquery.Document {
				t.Helper()
				response := httptest.NewRecorder()
				app.ServeHTTP(response, httptest.NewRequest(http.MethodGet, target, nil))
				if response.Code != http.StatusOK {
					t.Fatalf("%s: status %d, reported %v", target, response.Code, *reported)
				}
				cookies = response.Result().Cookies()
				doc, err := goquery.NewDocumentFromReader(response.Body)
				if err != nil {
					t.Fatal(err)
				}
				return doc
			}

			var rows []string
			get("/categories").Find("tbody tr").Each(func(_ int, row *goquery.Selection) {
				cells := row.Find("td").Map(func(_ int, cell *goquery.Selection) string { return cell.Text() })
				rows = append(rows, strings.Join(strings.Fields(strings.Join(cells, " ")), " "))
			})
			want := []string{"Food 1 below Food", "Fruit Food 2 below Fruit", "Apples Fruit 1 below Apples", "Pears Fruit 0 below Pears", "Cider Apples 0 below Cider"}
			if !slices.Equal(rows, want) {
				t.Errorf("the table shows %q, want %q", rows, want)
			}

			var shown []string
			get("/categories/2/view").Find(".ir-display-value").Each(func(_ int, value *goquery.Selection) {
				if value.Find(".ir-display-value").Length() == 0 { // not the list around the children
					shown = append(shown, strings.TrimSpace(value.Text()))
				}
			})
			if want := []string{"Fruit", "Food", "Apples", "Pears"}; !slices.Equal(shown, want) {
				t.Errorf("the view page shows %q, want %q", shown, want)
			}

			edit := get("/categories/2/edit").Find("form[hx-post]")
			values := url.Values{}
			var names []string
			edit.Find("input[name]").Each(func(_ int, input *goquery.Selection) {
				name := input.AttrOr("name", "")
				values.Add(name, input.AttrOr("value", ""))
				if name == "Name" || strings.HasSuffix(name, ".Name") {
					names = append(names, name)
				}
			})
			for i, name := range names {
				if want := []string{"Fruit", "Food", "Apples", "Pears"}; i >= len(want) || values.Get(name) != want[i] {
					t.Fatalf("the edit form holds %v, want %q", values, want)
				}
				values.Set(name, values.Get(name)+"!")
			}
			save := httptest.NewRequest(http.MethodPost, edit.AttrOr("hx-post", ""), strings.NewReader(values.Encode()))
			save.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			save.Header.Set("HX-Request", "true")
			for _, cookie := range cookies {
				save.AddCookie(cookie)
			}
			answer := httptest.NewRecorder()
			app.ServeHTTP(answer, save)
			if got, want := store.names(), []string{"Fruit!", "Food!", "Apples!", "Pears!"}; !slices.Equal(got, want) {
				t.Errorf("after saving, status %d (%.200s), reported %v, the store holds %q, want %q", answer.Code, answer.Body, *reported, got, want)
			}
		})
	}
}

// A record that holds itself, its own parent or one whose children point back
// at it, is an error on the page that asks for it, never a page that hangs or
// takes the process with it. A table's page shows the error in place of the
// table, as for any rows it can't load.
func TestARecordThatHoldsItselfFailsItsPage(t *testing.T) {
	own := &category{ID: 1, Name: "Food"}
	own.Parent = own
	food := &category{ID: 1, Name: "Food"}
	food.Children = []*category{{ID: 2, Name: "Fruit", Parent: food}}
	for name, record := range map[string]*category{"its own parent": own, "children that point back": food} {
		for target, status := range map[string]int{
			"/categories": http.StatusOK, "/categories/table/data": http.StatusInternalServerError,
			"/categories/1/edit": http.StatusInternalServerError, "/categories/1/view": http.StatusInternalServerError,
		} {
			rows := []category{*record}
			app, reported := categoryPages(t, slicedriver.New(&rows, nil))
			response := httptest.NewRecorder()
			app.ServeHTTP(response, httptest.NewRequest(http.MethodGet, target, nil))
			if response.Code != status {
				t.Errorf("%s, %s: status %d, want %d", name, target, response.Code, status)
			}
			if status == http.StatusOK {
				if body := response.Body.String(); !strings.Contains(body, widgetErrorText) || strings.Contains(body, "below Food") {
					t.Errorf("%s, %s: the page doesn't show the error in place of the table", name, target)
				}
				continue
			}
			if len(*reported) != 1 || !strings.Contains((*reported)[0].Error(), "model category holds itself") {
				t.Errorf("%s, %s: reported %v, want once that the record holds itself", name, target, *reported)
			}
		}
	}
}
