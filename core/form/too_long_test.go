package form_test

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/display"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/network/wrapper"
)

type article struct {
	ID    uint
	Title string
	Slug  string
	Notes string
}

func (a article) GetID() string { return strconv.FormatUint(uint64(a.ID), 10) }

// One text over 64 KB had every live request and save of its form refused with
// "Form state is too large. Reload it to continue.", and reloading lost the
// text. It is refused on its field instead: the text stays, the rest of the
// form works, and the form saves once the text is shorter.
func TestATextTooLongForTheFormIsRefusedOnItsField(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[article]()
	viewdefaults.RegisterDefaultViews()
	rows := []article{{ID: 1, Title: "Lamps", Slug: "lamps", Notes: "short"}}
	var hooksRead []string
	definition := form.New[article](slicedriver.New(&rows, nil)).ID("article").Operation("edit").Schema(
		fields.NewInput[article]("Title").Live().
			AfterStateUpdatedAs(func(title string, ctx *ctxform.Field[article]) (string, error) {
				return title, ctx.Set("Slug", strings.ToLower(title))
			}),
		fields.NewInput[article]("Slug"),
		fields.NewTextArea[article]("Notes").Required().Live().
			AfterStateUpdatedAs(func(notes string, _ *ctxform.Field[article]) (string, error) {
				hooksRead = append(hooksRead, notes)
				return notes, nil
			}).
			MutateStateBeforeValidation(func(notes string, _ *ctxform.Field[article]) (string, error) {
				hooksRead = append(hooksRead, notes)
				return notes, nil
			}),
	)
	resolvable := form.NewFormResolvable("articles/{id}", definition)
	initial := httptest.NewRequest(http.MethodGet, "/articles/1/form", nil)
	initial.SetPathValue("id", "1")
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)

	send := func(resolver, changed string, submitted url.Values) (*form.FormConcrete, int) {
		t.Helper()
		request := statefulFormRequest[article](t, http.MethodPost, "/articles/1/form/live?feid=article", checkpoint, cookies, "", submitted, []string{changed}, nil)
		request.SetPathValue("id", "1")
		request.Header.Set("HX-Request", "true")
		request.Header.Set("HX-Current-URL", "/articles/1/edit")
		request.Header.Set("X-Iridium-Field", changed)
		response := httptest.NewRecorder()
		concrete, err := registry.ResolveConcreteWithRequest[*form.FormResolvable[article], *form.FormConcrete, *ctxform.FormSubmit[article]](
			response, request, resolver, resolvable,
		)
		if err != nil {
			t.Fatalf("a form with %d bytes of notes: %v", len(submitted.Get("Notes")), err)
		}
		return concrete, response.Code
	}
	fieldOf := func(concrete *form.FormConcrete, name string) field.IField {
		t.Helper()
		index := slices.IndexFunc(concrete.FieldsArr, func(f field.IField) bool { return f.GetFormName() == name })
		return concrete.FieldsArr[index]
	}
	refused := func(concrete *form.FormConcrete, code int, want string, text string) {
		t.Helper()
		notes := fieldOf(concrete, "Notes")
		if code != http.StatusUnprocessableEntity || !slices.Equal(notes.GetValidationMessages(), []string{want}) {
			t.Fatalf("answered %d with %q, want %d with only %q", code, notes.GetValidationMessages(), http.StatusUnprocessableEntity, want)
		}
		if got := notes.GetValue(); len(got) != 1 || got[0] != text {
			t.Fatalf("the notes are shown as %.20q, want the text as typed", got)
		}
		required := notes.(interface{ IsRequired() bool }).IsRequired()
		if !required || !concrete.StateDirtyBool {
			t.Errorf("the refused notes are required: %v, and the form has changes: %v; want true and true", required, concrete.StateDirtyBool)
		}
		if len(hooksRead) != 0 {
			t.Fatalf("the notes' callbacks read %.20q, want none of the refused text", hooksRead)
		}
	}

	// 68.4 KB, by the size of its accented letters: 35,000 characters.
	long := strings.Repeat("\u00e9", 35000)
	const message = "This is too long: it takes up 68.4 KB, and the limit is 64 KB"
	concrete, code := send(resolvers.FormResolverLive, "Notes", url.Values{"Notes": {long}})
	refused(concrete, code, message, long)

	// Another field's live request sends the text again, and its own callback
	// still runs.
	checkpoint = concrete
	concrete, code = send(resolvers.FormResolverLive, "Title", url.Values{"Title": {"Desks"}, "Notes": {long}})
	refused(concrete, code, message, long)
	if slug := fieldOf(concrete, "Slug").GetValue(); !slices.Equal(slug, []string{"desks"}) {
		t.Fatalf("the title's callback left the slug %q, want desks", slug)
	}

	checkpoint = concrete
	concrete, code = send(resolvers.FormResolverAction, "Notes", url.Values{"Notes": {long}})
	refused(concrete, code, message, long)
	if rows[0] != (article{ID: 1, Title: "Lamps", Slug: "lamps", Notes: "short"}) {
		t.Fatalf("a refused save stored %+v", rows[0])
	}

	checkpoint = concrete
	if _, code = send(resolvers.FormResolverAction, "Notes", url.Values{"Notes": {"shorter"}}); code != http.StatusOK {
		t.Fatalf("a save of the shorter text answered %d", code)
	}
	if rows[0] != (article{ID: 1, Title: "Desks", Slug: "desks", Notes: "shorter"}) {
		t.Fatalf("saved %+v, want the edits made beside the long text too", rows[0])
	}
}

type guide struct {
	ID       uint
	Title    string
	Body     string
	Chapters []guideChapter
}

type guideChapter struct{ Text string }

func (g guide) GetID() string { return strconv.FormatUint(uint64(g.ID), 10) }

// A record whose stored text is over the limit couldn't be opened, whatever
// showed the text: its form answered 413, "Form state is too large". The limit
// is on what a browser sends, so the record opens, and a save keeps the text as
// it is stored until someone changes it.
func TestARecordWithALongStoredTextStaysEditable(t *testing.T) {
	const message = "This is too long: it takes up 87.9 KB, and the limit is 64 KB"
	stored := strings.Repeat("caf\u00e9\r\n", 12_000) // 84,000 bytes
	shown := strings.ReplaceAll(stored, "\r\n", "\n") // 72,000 bytes
	for name, test := range map[string]struct {
		control string // of a text the user can change
		text    field.IFormFieldResolvable[guide]
	}{
		"a text area":     {"Body", fields.NewTextArea[guide]("Body")},
		"a row's text":    {"Chapters[0].Text", repeater.NewRepeater[guide]("Chapters").Schema(fields.NewTextArea[guide]("Text"))},
		"read-only":       {"", fields.NewTextArea[guide]("Body").ReadOnly()},
		"disabled":        {"", fields.NewTextArea[guide]("Body").Disabled()},
		"hidden":          {"", fields.NewTextArea[guide]("Body").Hidden()},
		"a display field": {"", display.NewText[guide]("Body")},
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[guide]()
			viewdefaults.RegisterDefaultViews()
			rows := []guide{{ID: 1, Title: "Lamps", Body: stored, Chapters: []guideChapter{{Text: stored}}}}
			definition := form.New[guide](slicedriver.New(&rows, nil)).ID("guide").Operation("edit").RerenderAfterSubmit().
				Schema(fields.NewInput[guide]("Title"), test.text)
			mux := http.NewServeMux()
			form.RegisterRoutes(form.NewFormResolvable("guides/{id}", definition), wrapper.NewGeneralMux(mux))
			page, cookies := fillForm(t, mux, "/guides/1/form")
			send := func(route string, changes url.Values, want int) {
				t.Helper()
				response := browserSubmit(t, mux, "/guides/1/form/"+route+"?feid=guide", "/guides/1/edit", page, cookies, changes)
				if page = response.Body.String(); response.Code != want {
					t.Fatalf("the %s request answered %d, want %d (%s)", route, response.Code, want, firstBodyLine(page))
				}
			}
			saved := func(title string) {
				t.Helper()
				if rows[0].Title != title || rows[0].Body != stored || rows[0].Chapters[0].Text != stored {
					t.Fatalf("saved the title %q with texts of %d and %d bytes, want %q and the stored texts", rows[0].Title, len(rows[0].Body), len(rows[0].Chapters[0].Text), title)
				}
			}

			send("live", url.Values{"Title": {"Desks"}}, http.StatusOK)
			send("action", url.Values{"Title": {"Desks"}}, http.StatusOK)
			saved("Desks")
			if test.control == "" {
				return
			}

			// A change to it is held to the limit, for as long as it stands.
			longer := strings.Repeat("abcdefghi\n", 9_000)
			for _, route := range []string{"live", "action"} {
				send(route, url.Values{test.control: {longer}}, http.StatusUnprocessableEntity)
				if !strings.Contains(page, message) || browserValues(t, page).Get(test.control) != longer {
					t.Fatalf("the %s request shows a text of %d bytes, and its refusal: %v; want the text as typed and why it's refused", route, len(browserValues(t, page).Get(test.control)), strings.Contains(page, message))
				}
			}
			saved("Desks")
			send("action", url.Values{"Title": {"Chairs"}, test.control: {shown}}, http.StatusOK)
			saved("Chairs")
		})
	}
}

// All of a form's values together are still held to the draft's own limit. The
// user is told the form is too large, and the log which limit it is over.
func TestAFormOverTheDraftsLimitIsNamedInTheLog(t *testing.T) {
	recorder := &warningRecorder{}
	previousLogger, previousEnabled, previousLevel := logger.Log, logger.Enabled(), logger.GetLevel()
	logger.SetLogger(recorder)
	logger.SetEnabled(true)
	logger.SetLevel(config.LogLevelWarn)
	t.Cleanup(func() {
		logger.SetLogger(previousLogger)
		logger.SetEnabled(previousEnabled)
		logger.SetLevel(previousLevel)
	})
	configureStatefulForms(t)
	batch.RegisterUserType[guide]()
	viewdefaults.RegisterDefaultViews()
	rows := []guide{{ID: 1, Title: "Lamps", Body: strings.Repeat("a", 800_000)}}
	definition := form.New[guide](slicedriver.New(&rows, nil)).ID("guide").Operation("edit").
		Schema(fields.NewTextArea[guide]("Body"))
	mux := http.NewServeMux()
	form.RegisterRoutes(form.NewFormResolvable("guides/{id}", definition), wrapper.NewGeneralMux(mux))
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/guides/1/form", nil))
	if body := strings.TrimSpace(response.Body.String()); response.Code != http.StatusRequestEntityTooLarge || body != "This form holds too much. Shorten or remove some of it and try again." {
		t.Errorf("answered %d with %q, want %d and only that the form is too large", response.Code, firstBodyLine(body), http.StatusRequestEntityTooLarge)
	}
	if warnings := recorder.all(); !strings.Contains(warnings, "FormStateLimits.MaxPlaintextBytes is 786432") {
		t.Errorf("the log says %q, want it to name the limit", warnings)
	}
}

// A form reads its text's line breaks as the browser counts them, so a text at
// the limit is not refused for the bytes a multipart body adds to each.
func TestATextAtTheLimitIsAccepted(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[article]()
	viewdefaults.RegisterDefaultViews()
	rows := []article{{ID: 1, Notes: "short"}}
	definition := form.New[article](slicedriver.New(&rows, nil)).ID("article").Operation("edit").
		Schema(fields.NewTextArea[article]("Notes").MaxLength(64 << 10))
	resolvable := form.NewFormResolvable("articles/{id}", definition)
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
	initial := httptest.NewRequest(http.MethodGet, "/articles/1/form", nil)
	initial.SetPathValue("id", "1")
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)

	request := statefulFormRequest[article](t, http.MethodPost, "/articles/1/form/action?feid=article", checkpoint, cookies, "",
		url.Values{"Notes": {strings.Repeat("abc\r\n", 16<<10)}}, []string{"Notes"}, nil)
	request.Header.Set("HX-Request", "true")
	request.Header.Set("HX-Current-URL", "/articles/1/edit")
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	if response.Code != http.StatusOK || rows[0].Notes != strings.Repeat("abc\n", 16<<10) {
		t.Fatalf("a save of a text at the limit answered %d and stored %d bytes, want %d", response.Code, len(rows[0].Notes), 64<<10)
	}
}

// A MaxLength over what a form holds of one value let the browser take a text
// that every request then refused. The app doesn't start with one; the limit is
// the one of the app whose mux the form registers on.
func TestAMaxLengthOverTheFormsLimitStopsTheApp(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[article]()
	register := func(mux wrapper.IMux, schema ...field.IFormFieldResolvable[article]) (message string) {
		defer func() {
			if stopped := recover(); stopped != nil {
				message = fmt.Sprint(stopped)
			}
		}()
		form.RegisterRoutes(form.NewFormResolvable("articles", form.New[article](nil).Schema(schema...)), mux)
		return ""
	}
	raised := config.New()
	raised.FormStateLimits.MaxStringBytes = 100_000
	inApp := func(cfg *config.IridiumConfig) wrapper.IMux {
		general := wrapper.NewGeneralMux(http.NewServeMux()).InContext(config.NewContext(context.Background(), cfg))
		return wrapper.NewPrefixMux(general.WithMiddleware(), "/admin")
	}

	for name, schema := range map[string]field.IFormFieldResolvable[article]{
		"a text area":      fields.NewTextArea[article]("Notes").MaxLength(100_000),
		"an input":         fields.NewInput[article]("Notes").MaxLength(100_000),
		"a repeater's row": repeater.NewRepeater[article]("Lines").Schema(fields.NewTextArea[article]("Notes").MaxLength(100_000)),
	} {
		message := register(inApp(config.New()), schema)
		for _, want := range []string{`"Notes"`, "MaxLength(100000)", "65536 bytes", "FormStateLimits.MaxStringBytes"} {
			if !strings.Contains(message, want) {
				t.Errorf("%s: registering the form stopped with %q, want it to name %s", name, message, want)
			}
		}
	}
	for name, message := range map[string]string{
		"at the limit":           register(inApp(config.New()), fields.NewTextArea[article]("Notes").MaxLength(64<<10)),
		"under a raised limit":   register(inApp(raised), fields.NewTextArea[article]("Notes").MaxLength(100_000)),
		"worked out per request": register(inApp(config.New()), fields.NewInput[article]("Notes").MaxLength(100_000).MaxLengthFn(func(*ctxform.Field[article]) (int, error) { return 10, nil })),
	} {
		if message != "" {
			t.Errorf("a MaxLength %s stopped the app: %s", name, message)
		}
	}
}
