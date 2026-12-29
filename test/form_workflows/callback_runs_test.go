package formworkflows_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/a-h/templ"

	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/display"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/field/layout/tabs"
	"github.com/goiridium/iridium/core/field/layout/wizard"
	"github.com/goiridium/iridium/core/files"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/formstate"
	"github.com/goiridium/iridium/core/iridium"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/core/resource"
	"github.com/goiridium/iridium/core/table"
	"github.com/goiridium/iridium/core/table/column/columns"
	"github.com/goiridium/iridium/core/table/tableactions"
	"github.com/goiridium/iridium/internal/apptest"
)

type countedTask struct {
	ID       uint
	Title    string
	Status   string
	Owner    string
	Notes    string
	Document string
	Lines    []countedLine
}

type countedLine struct{ Text string }

// countedCallbacks are the kinds of callback counted, in the order the table
// below shows them. The form's own run each time its definition is resolved,
// a layout's and a field's each time those are. A remote select asks its
// search, with an empty query, for its first options.
var countedCallbacks = []string{"Form", "Layout", "MaxCount", "Hidden", "Disabled", "Required", "Default", "Options", "FirstOptions", "Search"}

// callbackRuns counts how often each kind of callback ran.
type callbackRuns map[string]int

// says counts one run of a callback and answers with value.
func says[C, V any](ran callbackRuns, kind string, value V) func(C) (V, error) {
	return func(C) (V, error) {
		ran[kind]++
		return value, nil
	}
}

func (ran callbackRuns) row(request string) string {
	row := fmt.Sprintf("%-42s", request)
	for _, kind := range countedCallbacks {
		row += fmt.Sprintf(" %*d", len(kind), ran[kind])
	}
	return row
}

// countedForm is a form with one callback of each kind.
func countedForm(d *slicedriver.SliceDriver[countedTask], uploads files.FilePondDriver, id string, ran callbackRuns) *form.FormDefinitionResolvable[countedTask] {
	type field = *ctxform.Field[countedTask]
	return form.New[countedTask](d).ID(id).
		DisabledFn(says[*ctxform.FormSubmit[countedTask]](ran, "Form", false)).
		Schema(
			layout.NewCard[countedTask]("Task").HiddenFn(says[field](ran, "Layout", false)).Schema(
				fields.NewInput[countedTask]("Title").Live().
					HiddenFn(says[field](ran, "Hidden", false)).
					DisabledFn(says[field](ran, "Disabled", false)).
					RequiredFn(says[field](ran, "Required", true)),
				fields.NewSelect[countedTask]("Status").Live().
					OptionsFn(says[field](ran, "Options", []collections.Pair[string, string]{{Key: "open", Value: "Open"}, {Key: "done", Value: "Done"}})).
					AfterStateUpdated(func(state string, ctx *ctxform.Field[countedTask]) (string, error) {
						return state, ctx.Set("Notes", "now "+state)
					}),
				fields.NewSelect[countedTask]("Owner").Searchable().
					SearchResultsUsing(func(ctx *ctxform.SelectSearch) ([]collections.Pair[string, string], error) {
						if ctx.Search == "" {
							ran["FirstOptions"]++
						} else {
							ran["Search"]++
						}
						return []collections.Pair[string, string]{{Key: "u-1", Value: "Grace"}}, nil
					}),
				fields.NewTextArea[countedTask]("Notes").DefaultValueFn(says[field](ran, "Default", "none")),
			),
			fields.NewFileUpload[countedTask]("Document", uploads).Path("documents"),
			repeater.NewRepeater[countedTask]("Lines").
				MaxCountFn(says[*ctxform.FormSubmit[countedTask]](ran, "MaxCount", 5)).
				Schema(fields.NewInput[countedTask]("Text")),
		)
}

// countedWizard is a form whose second step shows for one status only.
func countedWizard(d *slicedriver.SliceDriver[countedTask], id string, ran callbackRuns) *form.FormDefinitionResolvable[countedTask] {
	type field = *ctxform.Field[countedTask]
	return form.New[countedTask](d).ID(id).
		DisabledFn(says[*ctxform.FormSubmit[countedTask]](ran, "Form", false)).
		Schema(wizard.NewWizard[countedTask]("Steps").Schema(
			wizard.NewWizardStep[countedTask]("Task").Schema(
				fields.NewInput[countedTask]("Title").HiddenFn(says[field](ran, "Hidden", false)),
				fields.NewSelect[countedTask]("Status").Live().
					OptionsFn(says[field](ran, "Options", []collections.Pair[string, string]{{Key: "open", Value: "Open"}, {Key: "done", Value: "Done"}})),
			),
			wizard.NewWizardStep[countedTask]("Closing").Schema(
				fields.NewTextArea[countedTask]("Notes"),
			).HiddenFn(func(ctx *ctxform.Field[countedTask]) (bool, error) {
				ran["Layout"]++
				status, err := ctx.GetRaw("Task/Status")
				return status != "done", err
			}),
		))
}

// serveCountedForms starts an app whose pages show the counted forms: a list
// with a row action that opens one in a modal, a page per operation, one that
// stays as it is after a save, one that leaves for the list, and a wizard.
func serveCountedForms(t *testing.T, ran callbackRuns) *http.ServeMux {
	t.Helper()
	configureStatefulForms(t)
	directory := t.TempDir()
	uploads := files.NewLocalFileUploader(filepath.Join(directory, "waiting"), filepath.Join(directory, "stored"), false)
	rows := []countedTask{{ID: 1, Title: "Paint the shed", Status: "open", Lines: []countedLine{{Text: "buy paint"}}}}
	d := slicedriver.New(&rows, nil)
	counted := func(id string) *form.FormDefinitionResolvable[countedTask] { return countedForm(d, uploads, id, ran) }

	mux := http.NewServeMux()
	app, err := iridium.NewApp(apptest.Config())
	if err != nil {
		t.Fatal(err)
	}
	app.RegisterPanels(panel.New(mux).ID("counted").Path("counted").PanelItems(
		resource.New[countedTask]("Tasks").Pages(
			pages.NewPanelTablePage[countedTask]("", "", table.New[countedTask](d).
				Columns(columns.NewText[countedTask]("Title")).
				RowActions(tableactions.NewRowAction[countedTask]("edit").ModalForm(counted("quick").Operation("edit")))),
			pages.NewPanelFormPage[countedTask]("create", "create", counted("create")).Operation("create"),
			pages.NewPanelFormRecordPage[countedTask]("edit", "{id}/edit", counted("edit")).Operation("edit"),
			pages.NewPanelFormRecordPage[countedTask]("stay", "{id}/stay", counted("stay").RerenderAfterSubmit()).Operation("edit"),
			pages.NewPanelFormRecordPage[countedTask]("leave", "{id}/leave", counted("leave").RerenderAfterSubmit().AfterAction(func(ctx *ctxform.FormSubmit[countedTask]) error {
				ctx.Redirect("tasks")
				return nil
			})).Operation("edit"),
			pages.NewPanelFormRecordPage[countedTask]("view", "{id}/view", counted("view")).Operation("view"),
			pages.NewPanelFormRecordPage[countedTask]("steps", "{id}/steps", countedWizard(d, "steps", ran)).Operation("edit"),
		),
	)).Initialize(mux)
	return mux
}

// A form resolves its fields, which runs each of their callbacks, more than
// once in a request: to check what the browser sent against the form as it
// was, as it is with the changes, and to render the result. The table counts
// the runs of each kind of callback in one request to each of a form's
// routes, so a change that adds a run, or takes one away, shows here.
//
// A wizard has no route of its own: its steps change in the browser, without
// a request.
func TestCallbackRunsPerRequest(t *testing.T) {
	want := `
request                                    Form Layout MaxCount Hidden Disabled Required Default Options FirstOptions Search
page: create                                  3      2        8      2        2        2       2       2            2      0
page: edit                                    2      1        5      1        1        1       0       1            1      0
page: view                                    2      1        5      1        0        1       0       1            1      0
live: a field changed                         2      3        7      3        4        5       0       1            1      0
live: its AfterStateUpdated sets another      3      3        9      1        1        1       0       2            1      0
live: a repeater row added                    3      1        9      1        1        1       0       1            1      0
refresh: nothing changed                      2      1        7      1        1        1       0       1            1      0
refresh: a field changed                      2      3        7      1        1        1       0       1            1      0
remote search                                 1      1        2      0        0        0       0       0            0      1
upload                                        1      1        3      1        1        1       0       0            0      0
upload removed                                1      1        3      1        1        1       0       0            0      0
save: refused                                 2      3        7      3        3        5       0       1            1      0
save                                          3      3        9      3        3        5       0       1            1      0
save: the form stays                          3      4       10      4        4        6       0       2            2      0
save: its AfterAction leaves the page         3      3        9      3        3        5       0       1            1      0
save: a record created                        3      3        9      3        3        5       1       1            1      0
modal: opened                                 2      1        5      1        1        1       0       1            1      0
modal: a field changed                        2      3        7      3        4        5       0       1            1      0
modal: saved                                  3      3        9      3        3        5       0       1            1      0
wizard: opened                                2      1        0      1        0        0       0       2            0      0
wizard: a field shows the next step           2      1        0      1        0        0       0       2            0      0
`
	ran := callbackRuns{}
	mux := serveCountedForms(t, ran)
	heading := fmt.Sprintf("%-42s", "request")
	for _, kind := range countedCallbacks {
		heading += " " + kind
	}
	got := []string{heading}
	count := func(request string, status int, send func() *httptest.ResponseRecorder) *httptest.ResponseRecorder {
		t.Helper()
		clear(ran)
		response := send()
		if response.Code != status {
			t.Fatalf("%s: status %d, want %d", request, response.Code, status)
		}
		got = append(got, ran.row(request))
		return response
	}
	page := func(path string) func() *httptest.ResponseRecorder {
		return func() *httptest.ResponseRecorder {
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
			return response
		}
	}
	const tasks = "/counted/tasks"
	edited := func(field, value string) url.Values { return url.Values{field: {value}} }

	count("page: create", http.StatusOK, page(tasks+"/create"))
	count("page: edit", http.StatusOK, page(tasks+"/1/edit"))
	count("page: view", http.StatusOK, page(tasks+"/1/view"))

	edit := open(t, mux, tasks+"/1/edit")
	count("live: a field changed", http.StatusOK, func() *httptest.ResponseRecorder { return edit.live("Title", "Paint the barn") })
	count("live: its AfterStateUpdated sets another", http.StatusOK, func() *httptest.ResponseRecorder { return edit.live("Status", "done") })
	count("live: a repeater row added", http.StatusOK, func() *httptest.ResponseRecorder {
		return edit.post("/form/live", nil, formstate.StructuralCommand{Type: formstate.StructuralCommandAdd, Path: "Lines"})
	})
	count("refresh: nothing changed", http.StatusOK, func() *httptest.ResponseRecorder { return edit.post("/form", nil) })
	count("refresh: a field changed", http.StatusOK, func() *httptest.ResponseRecorder { return edit.post("/form", edited("Notes", "bring ladders")) })
	count("remote search", http.StatusOK, func() *httptest.ResponseRecorder { return edit.search("Owner", "gr") })
	uploaded := count("upload", http.StatusOK, func() *httptest.ResponseRecorder { return edit.upload("Document", "plan.txt") })
	count("upload removed", http.StatusOK, func() *httptest.ResponseRecorder {
		return edit.remove("Document", strings.TrimSpace(uploaded.Body.String()))
	})
	count("save: refused", http.StatusUnprocessableEntity, func() *httptest.ResponseRecorder { return edit.save(edited("Title", "")) })
	count("save", http.StatusOK, func() *httptest.ResponseRecorder { return edit.save(edited("Title", "Paint the barn")) })
	stay := open(t, mux, tasks+"/1/stay")
	count("save: the form stays", http.StatusOK, func() *httptest.ResponseRecorder { return stay.save(edited("Title", "Paint the fence")) })
	leave := open(t, mux, tasks+"/1/leave")
	count("save: its AfterAction leaves the page", http.StatusOK, func() *httptest.ResponseRecorder { return leave.save(edited("Title", "Paint the hall")) })
	create := open(t, mux, tasks+"/create")
	count("save: a record created", http.StatusOK, func() *httptest.ResponseRecorder { return create.save(edited("Title", "Mow the lawn")) })

	const modal = tasks + "/actions/table/actions/1/edit/modal/form"
	count("modal: opened", http.StatusOK, page(modal))
	quick := open(t, mux, modal)
	count("modal: a field changed", http.StatusOK, func() *httptest.ResponseRecorder { return quick.live("Title", "Paint the gate") })
	count("modal: saved", http.StatusOK, func() *httptest.ResponseRecorder { return quick.save(edited("Title", "Paint the gate")) })

	count("wizard: opened", http.StatusOK, page(tasks+"/1/steps"))
	steps := open(t, mux, tasks+"/1/steps")
	count("wizard: a field shows the next step", http.StatusOK, func() *httptest.ResponseRecorder { return steps.live("Status", "done") })

	if table := strings.Join(got, "\n"); table != strings.TrimSpace(want) {
		t.Errorf("the callbacks ran this often:\n%s\n\nwant:\n%s", table, strings.TrimSpace(want))
	}
}

// A record with a place for each kind of field.
type fieldKinds struct {
	ID       uint
	Text     string
	Long     string
	Choice   string
	Native   string
	Several  []string
	Remote   string
	Radio    string
	On       bool
	Level    float64
	Colour   string
	When     time.Time
	Due      *time.Time
	Document string
	Photos   []string
	Extra    string
	Settings map[string]string
	Lines    []countedLine

	// What the display fields show: two fields can't share a name.
	ShownText, ShownChoice, ShownColour, ShownIcon, ShownImage string
	ShownSettings                                              map[string]string
	ShownLines                                                 []countedLine
}

// A page shows what its fields answered the first time unless one of them
// wrote to the form's state, so a kind of field that writes each time it
// resolves would resolve every page twice. Only a default for a value that
// was never stored does.
func TestAPageAsksEachKindOfFieldOnce(t *testing.T) {
	type field = *ctxform.Field[fieldKinds]
	choices := []collections.Pair[string, string]{{Key: "a", Value: "A"}, {Key: "b", Value: "B"}}
	due := time.Date(2026, 12, 24, 9, 30, 0, 0, time.UTC)
	records := map[string]fieldKinds{
		"a record without values": {ID: 1},
		"a record with values": {ID: 1, Text: "text", Long: "more text", Choice: "a", Native: "b", Several: []string{"a", "b"}, Remote: "a", Radio: "b", On: true, Level: 3,
			Colour: "#336699", When: due, Due: &due, Document: "plan.txt", Photos: []string{"one.png", "two.png"}, Extra: "x", Settings: map[string]string{"size": "large"}, Lines: []countedLine{{Text: "buy paint"}},
			ShownText: "text", ShownChoice: "a", ShownColour: "#336699", ShownIcon: "x", ShownImage: "plan.png", ShownSettings: map[string]string{"size": "large"}, ShownLines: []countedLine{{Text: "buy paint"}}},
	}
	for name, record := range records {
		for _, operation := range []string{"edit", "view"} {
			t.Run(operation+" "+name, func(t *testing.T) {
				configureStatefulForms(t)
				directory := t.TempDir()
				uploads := files.NewLocalFileUploader(filepath.Join(directory, "waiting"), filepath.Join(directory, "stored"), false)
				ran := callbackRuns{}
				kinds := 0
				asked := func(kind string) func(field) (bool, error) {
					kinds++
					return says[field](ran, kind, false)
				}
				def := form.New[fieldKinds](slicedriver.New(&[]fieldKinds{record}, nil)).ID("kinds").Schema(
					fields.NewInput[fieldKinds]("Text").HiddenFn(asked("input")),
					fields.NewTextArea[fieldKinds]("Long").HiddenFn(asked("text area")),
					fields.NewSelect[fieldKinds]("Choice").Options(choices).HiddenFn(asked("select")),
					fields.NewSelect[fieldKinds]("Native").Native().Options(choices).HiddenFn(asked("native select")),
					fields.NewSelect[fieldKinds]("Several").Multiple().Options(choices).HiddenFn(asked("select of several")),
					fields.NewSelect[fieldKinds]("Remote").Searchable().HiddenFn(asked("remote select")).
						SearchResultsUsing(func(*ctxform.SelectSearch) ([]collections.Pair[string, string], error) { return choices, nil }),
					fields.NewRadio[fieldKinds]("Radio").Options(choices).HiddenFn(asked("radio")),
					fields.NewSwitch[fieldKinds]("On").HiddenFn(asked("switch")),
					fields.NewRange[fieldKinds]("Level").HiddenFn(asked("range")),
					fields.NewColor[fieldKinds]("Colour").HiddenFn(asked("colour")),
					fields.NewTime[fieldKinds]("When").HiddenFn(asked("time")),
					fields.NewTime[fieldKinds]("Due").HiddenFn(asked("time that may be missing")),
					fields.NewFileUpload[fieldKinds]("Document", uploads).HiddenFn(asked("upload")),
					fields.NewFileUpload[fieldKinds]("Photos", uploads).Multiple().HiddenFn(asked("upload of several")),
					fields.NewCustom[fieldKinds]("Extra").Component(templ.Raw("extra")).HiddenFn(asked("custom")),
					repeater.NewKeyValue[fieldKinds]("Settings").HiddenFn(asked("key-value")),
					repeater.NewRepeater[fieldKinds]("Lines").HiddenFn(asked("repeater")).Schema(fields.NewInput[fieldKinds]("Text")),
					layout.NewCard[fieldKinds]("Card").HiddenFn(asked("card")).Schema(
						layout.NewGrid[fieldKinds]("Grid").HiddenFn(asked("grid")),
						layout.NewFieldSet[fieldKinds]("Set").HiddenFn(asked("field set")),
						tabs.NewTabContainer[fieldKinds]("Tabs").HiddenFn(asked("tabs")).Schema(
							tabs.NewTab[fieldKinds]("Tab").HiddenFn(asked("tab")),
						),
					),
					wizard.NewWizard[fieldKinds]("Wizard").HiddenFn(asked("wizard")).Schema(
						wizard.NewWizardStep[fieldKinds]("Step").HiddenFn(asked("wizard step")).Schema(
							display.NewText[fieldKinds]("ShownText").HiddenFn(asked("shown text")),
							display.NewBadge[fieldKinds]("ShownChoice").HiddenFn(asked("shown badge")),
							display.NewColor[fieldKinds]("ShownColour").HiddenFn(asked("shown colour")),
							display.NewIcon[fieldKinds]("ShownIcon").HiddenFn(asked("shown icon")),
							display.NewImage[fieldKinds]("ShownImage").HiddenFn(asked("shown image")),
							display.NewKeyValue[fieldKinds]("ShownSettings").HiddenFn(asked("shown key-value")),
							display.NewRepeater[fieldKinds]("ShownLines").HiddenFn(asked("shown rows")).Schema(display.NewText[fieldKinds]("Text")),
						),
					),
				)
				mux := http.NewServeMux()
				app, err := iridium.NewApp(apptest.Config())
				if err != nil {
					t.Fatal(err)
				}
				app.RegisterPanels(panel.New(mux).ID("kinds").Path("kinds").PanelItems(resource.New[fieldKinds]("Kinds").Pages(
					pages.NewPanelFormRecordPage[fieldKinds]("record", "{id}", def).Operation(operation),
				))).Initialize(mux)
				response := httptest.NewRecorder()
				mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/kinds/kinds/1", nil))
				if response.Code != http.StatusOK {
					t.Fatalf("the page answered %d: %s", response.Code, response.Body)
				}
				if len(ran) != kinds {
					t.Errorf("%d kinds of field were asked, of %d", len(ran), kinds)
				}
				for kind, runs := range ran {
					if runs != 1 {
						t.Errorf("%s: asked %d times", kind, runs)
					}
				}
			})
		}
	}
}
