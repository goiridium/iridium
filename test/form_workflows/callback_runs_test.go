package formworkflows_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"testing"

	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout"
	"github.com/goiridium/iridium/core/field/layout/repeater"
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
// stays as it is after a save, and a wizard.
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
page: create                                  4      2       10      2        2        2       2       2            2      0
page: edit                                    4      2       10      2        2        2       0       2            2      0
page: view                                    4      2       10      2        0        2       0       2            2      0
live: a field changed                         5      3       12      4        5        8       0       1            1      0
live: its AfterStateUpdated sets another      5      3       12      1        1        1       0       2            1      0
live: a repeater row added                    5      1       14      1        1        1       0       1            1      0
refresh: nothing changed                      3      1        8      1        1        1       0       1            1      0
refresh: a field changed                      3      3        8      1        1        1       0       1            1      0
remote search                                 1      1        2      0        0        0       0       0            0      1
upload                                        1      1        3      1        1        1       0       0            0      0
upload removed                                1      1        3      1        1        1       0       0            0      0
save: refused                                 5      3       12      3        3        5       0       1            1      0
save                                          6      4       15      4        4        6       0       2            2      0
save: the form stays                          6      4       15      4        4        6       0       2            2      0
save: a record created                        6      4       15      4        4        6       1       2            2      0
modal: opened                                 4      2       10      2        2        2       0       2            2      0
modal: a field changed                        5      3       12      4        5        8       0       1            1      0
modal: saved                                  6      4       15      4        4        6       0       2            2      0
wizard: opened                                4      2        0      2        0        0       0       4            0      0
wizard: a field shows the next step           5      1        0      1        0        0       0       3            0      0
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
