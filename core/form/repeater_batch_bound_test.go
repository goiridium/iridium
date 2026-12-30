package form_test

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/formstate"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/network/wrapper"
)

var toastsInResponse = regexp.MustCompile(`<!--iridium-toasts:([A-Za-z0-9+/=]+)-->$`)

// toastsIn returns the markup of the toasts a response ends with.
func toastsIn(t *testing.T, body string) []string {
	t.Helper()
	match := toastsInResponse.FindStringSubmatch(body)
	if match == nil {
		return nil
	}
	payload, err := base64.StdEncoding.DecodeString(match[1])
	if err != nil {
		t.Fatal(err)
	}
	var toasts []notification.NotifySSE
	if err := json.Unmarshal(payload, &toasts); err != nil {
		t.Fatal(err)
	}
	var markup []string
	for _, toast := range toasts {
		markup = append(markup, toast.HTML)
	}
	return markup
}

// The clicks made during a request come in the next one together. A change to
// a repeater's rows that didn't fit, such as an add past the maximum, refused
// them all, and the hooks of the fields edited meanwhile never ran. Each
// change is held to the bounds the form has now, counting the rows as the
// changes before it left them. A save stays all or nothing.
func TestRowChangesThatFitAreMadeAndTheOthersAreExplained(t *testing.T) {
	add := formstate.StructuralCommand{Type: formstate.StructuralCommandAdd, Path: "Lines"}
	remove := func(row string) formstate.StructuralCommand {
		return formstate.StructuralCommand{Type: formstate.StructuralCommandRemove, Path: "Lines", ItemID: row}
	}
	type limits struct {
		min, max int
		disabled bool
	}
	for name, test := range map[string]struct {
		lines       int
		shown, now  limits // as the page is rendered, and as the changes arrive
		changes     func(rows []string) []formstate.StructuralCommand
		want        int
		explanation string
		saves       bool
	}{
		"adds that all fit": {
			lines: 1, shown: limits{max: 3}, now: limits{max: 3}, want: 3, saves: true,
			changes: func([]string) []formstate.StructuralCommand { return []formstate.StructuralCommand{add, add} },
		},
		"more adds than the maximum leaves room for": {
			lines: 1, shown: limits{max: 3}, now: limits{max: 3}, want: 3, explanation: "Maximum number of items: 3",
			changes: func([]string) []formstate.StructuralCommand {
				return []formstate.StructuralCommand{add, add, add, add}
			},
		},
		"adds past a maximum that went down meanwhile": {
			lines: 1, shown: limits{max: 5}, now: limits{max: 2}, want: 2, explanation: "Maximum number of items: 2",
			changes: func([]string) []formstate.StructuralCommand { return []formstate.StructuralCommand{add, add, add} },
		},
		"more removes than the minimum allows": {
			lines: 3, shown: limits{min: 2, max: 3}, now: limits{min: 2, max: 3}, want: 2, explanation: "Minimum number of items: 2",
			changes: func(rows []string) []formstate.StructuralCommand {
				return []formstate.StructuralCommand{remove(rows[0]), remove(rows[1])}
			},
		},
		"a second click on a row's remove": {
			lines: 3, shown: limits{max: 3}, now: limits{max: 3}, want: 2,
			changes: func(rows []string) []formstate.StructuralCommand {
				return []formstate.StructuralCommand{remove(rows[0]), remove(rows[0])}
			},
		},
		"an add to a repeater disabled meanwhile": {
			lines: 1, shown: limits{max: 3}, now: limits{max: 3, disabled: true}, want: 1, explanation: "That change could not be applied.",
			changes: func([]string) []formstate.StructuralCommand { return []formstate.StructuralCommand{add} },
		},
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[repCountModel]()
			viewdefaults.RegisterDefaultViews()
			current := test.shown
			titleHooks := 0
			stored := []repCountModel{{ID: 1, Title: "t", Lines: make([]repCountLine, test.lines)}}
			definition := form.New[repCountModel](slicedriver.New(&stored, nil)).ID("rc").Operation("edit").Schema(
				fields.NewInput[repCountModel]("Title").Live().AfterStateUpdated(func(title string, _ *ctxform.Field[repCountModel]) (string, error) {
					titleHooks++
					return title, nil
				}),
				repeater.NewRepeater[repCountModel]("Lines").Deletable().
					MinCountFn(func(*ctxform.FormSubmit[repCountModel]) (int, error) { return current.min, nil }).
					MaxCountFn(func(*ctxform.FormSubmit[repCountModel]) (int, error) { return current.max, nil }).
					DisabledFn(func(*ctxform.Field[repCountModel]) (bool, error) { return current.disabled, nil }).
					Schema(fields.NewInput[repCountModel]("Text")),
			)
			h := &repCountHarness{mux: http.NewServeMux()}
			h.resolvable = form.NewFormResolvable("rc/{id}", definition)
			form.RegisterRoutes(h.resolvable, wrapper.NewGeneralMux(h.mux))
			checkpoint, cookies, cards := h.render(t)
			current = test.now

			send := func(route string) *httptest.ResponseRecorder {
				meta, err := json.Marshal(formstate.SubmissionMeta{
					Version: formstate.SubmissionMetaProtocolVersion, Commands: test.changes(cards["Lines"]),
				})
				if err != nil {
					t.Fatal(err)
				}
				values := lineValues("Lines", stored[0].Lines)
				values.Set("Title", "changed")
				request := statefulFormRequest[repCountModel](t, http.MethodPost, "/rc/1/form/"+route+"?feid=rc", checkpoint, cookies, "",
					values, nil, url.Values{form.MetaFieldName: {string(meta)}})
				request.Header.Set("HX-Request", "true")
				request.Header.Set("X-Iridium-Field", "Lines")
				response := httptest.NewRecorder()
				notification.InResponse(h.mux).ServeHTTP(response, request)
				return response
			}

			live := send("live")
			body := live.Body.String()
			if rows := strings.Count(body, "data-repeater-index="); live.Code != http.StatusOK || rows != test.want {
				t.Fatalf("the live update answered %d with %d rows, want %d (%s)", live.Code, rows, test.want, firstBodyLine(body))
			}
			toasts := strings.Join(toastsIn(t, body), "")
			if explained := strings.Contains(toasts, "Lines") && strings.Contains(toasts, test.explanation); explained != (test.explanation != "") {
				t.Errorf("the user is told %q, want %q", toasts, test.explanation)
			}
			if titleHooks != 1 {
				t.Errorf("the hook of the title edited with them ran %d times, want once", titleHooks)
			}

			save := send("action")
			refused := save.Code == http.StatusBadRequest && strings.Contains(save.Body.String(), "That change could not be applied.")
			if saved := stored[0].Title == "changed"; saved != test.saves || refused == test.saves {
				t.Errorf("the save answered %d and stored %+v, want all of it or nothing (%s)", save.Code, stored[0], firstBodyLine(save.Body.String()))
			}
		})
	}
}

// A row moved right after another change to the rows, which the page didn't show
// yet, was left out of the live update and had the save refused: the order it
// sends is that of the rows on the page. It moves the rows it names.
func TestARowMovesRightAfterAnotherChangeToTheRows(t *testing.T) {
	type command = formstate.StructuralCommand
	move := func(rows ...string) command {
		return command{Type: formstate.StructuralCommandReorder, Path: "Lines", Order: rows}
	}
	for name, test := range map[string]struct {
		changes func(rows []string) []command
		want    []string
	}{
		"an add": {
			changes: func(rows []string) []command {
				return []command{{Type: formstate.StructuralCommandAdd, Path: "Lines"}, move(rows[1], rows[0], rows[2])}
			},
			want: []string{"b", "a", "c", ""},
		},
		"a remove": {
			changes: func(rows []string) []command {
				return []command{{Type: formstate.StructuralCommandRemove, Path: "Lines", ItemID: rows[0]}, move(rows[0], rows[2], rows[1])}
			},
			want: []string{"c", "b"},
		},
		"a duplicate": {
			changes: func(rows []string) []command {
				return []command{{Type: formstate.StructuralCommandDuplicate, Path: "Lines", ItemID: rows[0]}, move(rows[2], rows[0], rows[1])}
			},
			want: []string{"c", "a", "a", "b"},
		},
	} {
		for _, route := range []string{"live", "action"} {
			t.Run(name+" by "+route, func(t *testing.T) {
				configureStatefulForms(t)
				batch.RegisterUserType[repCountModel]()
				viewdefaults.RegisterDefaultViews()
				stored := []repCountModel{{ID: 1, Title: "t", Lines: []repCountLine{{"a"}, {"b"}, {"c"}}}}
				definition := form.New[repCountModel](slicedriver.New(&stored, nil)).ID("rc").Operation("edit").RerenderAfterSubmit().Schema(
					fields.NewInput[repCountModel]("Title"),
					repeater.NewRepeater[repCountModel]("Lines").Deletable().Duplicable().Reorderable().
						Schema(fields.NewInput[repCountModel]("Text")),
				)
				mux := http.NewServeMux()
				form.RegisterRoutes(form.NewFormResolvable("rc/{id}", definition), wrapper.NewGeneralMux(mux))
				page, cookies := fillForm(t, mux, "/rc/1/form")
				lines := func(body string) (ids, texts []string) {
					doc, err := goquery.NewDocumentFromReader(strings.NewReader(body))
					if err != nil {
						t.Fatal(err)
					}
					doc.Find("[data-repeater-card]").Each(func(_ int, card *goquery.Selection) {
						ids = append(ids, card.AttrOr("data-repeater-item-id", ""))
						texts = append(texts, card.Find("input[name$='.Text']").AttrOr("value", ""))
					})
					return ids, texts
				}
				ids, _ := lines(page)
				meta, err := json.Marshal(formstate.SubmissionMeta{Version: formstate.SubmissionMetaProtocolVersion, Commands: test.changes(ids)})
				if err != nil {
					t.Fatal(err)
				}
				values := browserValues(t, page)
				values.Set(form.MetaFieldName, string(meta))
				response := postForm(notification.InResponse(mux), "/rc/1/form/"+route+"?feid=rc", "/rc/1/edit", values, cookies, "Lines")
				body := response.Body.String()
				if _, shown := lines(body); response.Code != http.StatusOK || !slices.Equal(shown, test.want) {
					t.Fatalf("answered %d with the rows %q, want %q (%s)", response.Code, shown, test.want, firstBodyLine(body))
				}
				if toasts := strings.Join(toastsIn(t, body), ""); strings.Contains(toasts, "could not be applied") {
					t.Errorf("the user is told %q", toasts)
				}
				if route == "live" {
					return
				}
				var saved []string
				for _, line := range stored[0].Lines {
					saved = append(saved, line.Text)
				}
				if !slices.Equal(saved, test.want) {
					t.Errorf("saved the rows %q, want %q", saved, test.want)
				}
			})
		}
	}
}
