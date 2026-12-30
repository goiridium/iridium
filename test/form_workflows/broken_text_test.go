package formworkflows_test

import (
	"fmt"
	"net/http"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"testing"

	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/iridium"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/core/resource"
	"github.com/goiridium/iridium/internal/apptest"
)

type importedShop struct {
	ID                              int
	Name, Group, Code, Number, City string
	Lines                           []importedLine
	Notes                           string
}

type importedLine struct {
	ID   int
	Text string
}

func (s importedShop) GetID() string { return strconv.Itoa(s.ID) }
func (l importedLine) GetID() string { return strconv.Itoa(l.ID) }

// Imported data can hold bytes that aren't UTF-8, or a NUL, which a browser
// shows and sends back as U+FFFD. The form took that for an edit: saving
// another field stored the U+FFFD over the bytes, for good, and refused a
// select on such an option. With a NUL the form didn't open.
func TestAStoredTextThatIsNotUTF8IsKeptUntilItChanges(t *testing.T) {
	configureStatefulForms(t)
	stored := importedShop{
		ID: 1, Name: "Caf\xe9 Li\xe9ge", Notes: "one\r\ntwo\x00 " + strings.Repeat("\xe9", 70<<10), Group: "Caf\xe9s", Code: "\xf0\x9f\x98", Number: "4\x002", City: "Paris",
		Lines: []importedLine{{ID: 7, Text: "th\xe9"}},
	}
	rows := []importedShop{stored}
	groups := []collections.Pair[string, string]{{Key: "Caf\xe9s", Value: "Cafés"}, {Key: "Bars", Value: "Bars"}}
	def := form.New[importedShop](slicedriver.New(&rows, nil)).ID("shop").Schema(
		fields.NewInput[importedShop]("Name").Live(), fields.NewTextArea[importedShop]("Notes"),
		fields.NewSelect[importedShop]("Group").Native().Options(groups),
		fields.NewInput[importedShop]("Code").ReadOnly(true), fields.NewInput[importedShop]("Number").Hidden(true),
		fields.NewInput[importedShop]("City"),
		repeater.NewRepeater[importedShop]("Lines").Schema(fields.NewInput[importedShop]("Text")),
	)
	mux := http.NewServeMux()
	app, err := iridium.NewApp(apptest.Config())
	if err != nil {
		t.Fatal(err)
	}
	app.RegisterPanels(panel.New(mux).ID("p").Path("p").PanelItems(resource.New[importedShop]("Shops").Pages(
		pages.NewPanelFormPage[importedShop]("edit", "{id}/edit", def).Operation("edit"),
	))).Initialize(mux)

	f := open(t, mux, "/p/shops/1/edit")
	if got, want := f.values.Get("Name"), "Caf\uFFFD Li\uFFFDge"; got != want {
		t.Fatalf("the browser is shown the name %q, want %q", got, want)
	}
	if saved := f.save(url.Values{"City": {"Lyon"}}); saved.Code != http.StatusOK {
		t.Fatalf("save: status %d, %.200q", saved.Code, saved.Body.String())
	}
	want := stored
	want.City = "Lyon"
	if !reflect.DeepEqual(rows[0], want) {
		t.Errorf("after an edit of the city, stored\n%.200q, want\n%.200q", fmt.Sprint(rows[0]), fmt.Sprint(want))
	}

	if saved := open(t, mux, "/p/shops/1/edit").save(url.Values{"Name": {"Caf\uFFFD Liège"}}); saved.Code != http.StatusOK {
		t.Fatalf("save: status %d, %.200q", saved.Code, saved.Body.String())
	}
	if want.Name = "Caf\uFFFD Liège"; !reflect.DeepEqual(rows[0], want) {
		t.Errorf("after an edit of the name, stored\n%.200q, want\n%.200q", fmt.Sprint(rows[0]), fmt.Sprint(want))
	}
}
