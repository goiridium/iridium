package form_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/layout/repeater"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/formstate"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type repCountLine struct {
	Text string
}

type repCountNote struct {
	Note *string
}

type repCountBase struct {
	Tagged []repCountLine `form:"tagged_lines"`
}

type repCountModel struct {
	ID    uint
	Title string
	Lines []repCountLine
	Notes []repCountNote
	repCountBase
}

type repCountHarness struct {
	rows       []repCountModel
	resolvable *form.FormResolvable[repCountModel]
	mux        *http.ServeMux
}

func newRepCountHarness(t *testing.T, row repCountModel) *repCountHarness {
	t.Helper()
	configureStatefulForms(t)
	batch.RegisterUserType[repCountModel]()
	viewdefaults.RegisterDefaultViews()
	h := &repCountHarness{rows: []repCountModel{row}, mux: http.NewServeMux()}
	d := slicedriver.NewSliceDriver(&h.rows, nil)
	definition := form.NewForm[repCountModel](d).FEID("rc").Operation("edit").Schema(
		components.NewInputResolvable[repCountModel, string]("Title"),
		repeater.NewRepeaterResolvable[repCountModel]("Lines").Deletable().
			Schema(components.NewInputResolvable[repCountModel, string]("Text")),
		repeater.NewRepeaterResolvable[repCountModel]("Notes").
			Schema(components.NewInputResolvable[repCountModel, *string]("Note")),
		repeater.NewRepeaterResolvable[repCountModel]("tagged_lines").
			Schema(components.NewInputResolvable[repCountModel, string]("Text")),
	)
	h.resolvable = form.NewFormResolvable("rc/{id}", definition).Action(func(ctx *ctxForm.FormSubmit[repCountModel]) error {
		_, err := ctx.Save()
		return err
	})
	form.RegisterRoutes(h.resolvable, wrapper.NewGeneralMux(h.mux))
	return h
}

// render runs the edit form's first render and returns the checkpoint, the
// session cookies and each repeater's card count.
func (h *repCountHarness) render(t *testing.T) (*form.FormConcrete, []*http.Cookie, map[string][]string) {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/rc/1/form", nil)
	req.SetPathValue("id", "1")
	checkpoint, cookies := renderStatefulFormRequest(t, h.resolvable, req)
	cards := map[string][]string{}
	for _, f := range checkpoint.FieldsArr {
		if r, ok := f.(*repeater.RepeaterConcrete); ok {
			cards[r.GetName()] = r.RepeaterStateItemIDs()
		}
	}
	return checkpoint, cookies, cards
}

func (h *repCountHarness) submit(t *testing.T, checkpoint *form.FormConcrete, cookies []*http.Cookie, values url.Values, extra url.Values) *httptest.ResponseRecorder {
	t.Helper()
	r := statefulFormRequest[repCountModel](t, http.MethodPost, "/rc/1/form/action?feid=rc", checkpoint, cookies, "", values, []string{"Title"}, extra)
	r.Header.Set("HX-Request", "true")
	r.Header.Set("HX-Current-URL", "/rc/1/edit")
	rec := httptest.NewRecorder()
	h.mux.ServeHTTP(rec, r)
	return rec
}

func lineValues(prefix string, lines []repCountLine) url.Values {
	values := url.Values{}
	for i, line := range lines {
		values.Set(fmt.Sprintf("%s[%d].Text", prefix, i), line.Text)
	}
	return values
}

// The card count came from the draft's value keys, and the first render's
// draft leaves out empty values. An item whose values were all empty (or nil)
// therefore had no key: [a, "", c, ""] rendered as 2 cards, the next pass
// kept only those cards' values and rendered 1, and saving any change to the
// record deleted "", "c" and "". The count now comes from the model.
func TestRepeaterKeepsItemsWhoseValuesAreEmpty(t *testing.T) {
	note := "kept"
	lines := []repCountLine{{"a"}, {""}, {"c"}, {""}}
	h := newRepCountHarness(t, repCountModel{
		ID: 1, Title: "t", Lines: lines,
		Notes:        []repCountNote{{&note}, {nil}, {&note}},
		repCountBase: repCountBase{Tagged: []repCountLine{{""}, {"b"}}},
	})

	checkpoint, cookies, cards := h.render(t)
	for name, want := range map[string]int{"Lines": 4, "Notes": 3, "tagged_lines": 2} {
		if got := len(cards[name]); got != want {
			t.Errorf("%s: %d cards, want %d (one per item)", name, got, want)
		}
	}

	values := lineValues("Lines", lines)
	values.Set("Title", "changed")
	values.Set("Notes[0].Note", "kept")
	values.Set("Notes[1].Note", "")
	values.Set("Notes[2].Note", "kept")
	values.Set("tagged_lines[0].Text", "")
	values.Set("tagged_lines[1].Text", "b")
	if rec := h.submit(t, checkpoint, cookies, values, nil); rec.Code != http.StatusOK {
		t.Fatalf("save: status %d, body %q", rec.Code, firstBodyLine(rec.Body.String()))
	}
	saved := h.rows[0]
	if saved.Title != "changed" {
		t.Fatalf("save did not run: %+v", saved)
	}
	if len(saved.Lines) != 4 || saved.Lines[2].Text != "c" {
		t.Errorf("Lines after save = %+v, want %+v", saved.Lines, lines)
	}
	if len(saved.Notes) != 3 || saved.Notes[2].Note == nil || *saved.Notes[2].Note != "kept" {
		t.Errorf("Notes after save = %d items, want 3 with the last kept", len(saved.Notes))
	}
	if len(saved.Tagged) != 2 || saved.Tagged[1].Text != "b" {
		t.Errorf("tagged_lines after save = %+v, want 2 items", saved.Tagged)
	}
}

// MaxCount defaults to 100 and also cut existing items: a record with 120
// items rendered 100 cards, and saving any change deleted the other 20. The
// cap now only limits adding.
func TestRepeaterKeepsItemsBeyondMaxCount(t *testing.T) {
	lines := make([]repCountLine, 120)
	for i := range lines {
		lines[i] = repCountLine{Text: fmt.Sprintf("line %d", i)}
	}
	h := newRepCountHarness(t, repCountModel{ID: 1, Title: "t", Lines: lines})

	checkpoint, cookies, cards := h.render(t)
	if got := len(cards["Lines"]); got != 120 {
		t.Fatalf("Lines: %d cards, want all 120 items", got)
	}

	values := lineValues("Lines", lines)
	values.Set("Title", "changed")

	// Adding past the cap is still rejected.
	meta, _ := json.Marshal(formstate.SubmissionMeta{
		Version:  formstate.SubmissionMetaProtocolVersion,
		Commands: []formstate.StructuralCommand{{Type: "add", Path: "Lines"}},
	})
	if rec := h.submit(t, checkpoint, cookies, values, url.Values{form.MetaFieldName: {string(meta)}}); rec.Code < 400 || rec.Code >= 500 {
		t.Fatalf("add past the cap: status %d, want a 4xx rejection", rec.Code)
	}

	if rec := h.submit(t, checkpoint, cookies, values, nil); rec.Code != http.StatusOK {
		t.Fatalf("save: status %d, body %q", rec.Code, firstBodyLine(rec.Body.String()))
	}
	if saved := h.rows[0]; saved.Title != "changed" || len(saved.Lines) != 120 || saved.Lines[119].Text != "line 119" {
		t.Fatalf("after save: title %q, %d lines, want 120", saved.Title, len(saved.Lines))
	}
}

type repLockedModel struct {
	ID       uint
	Title    string
	Locked   []repCountLine
	Secret   []repCountLine
	ReadOnly []repCountLine
	Editable []repCountLine
}

// Saving rebuilt every repeater's rows from the draft fields the user may
// change, after dropping the record's rows. A disabled or hidden repeater,
// or one whose fields are read-only, contributed no fields, so saving any
// other change to the record saved those lists empty.
func TestSavingKeepsRepeatersTheUserCannotChange(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[repLockedModel]()
	viewdefaults.RegisterDefaultViews()
	rows := []repLockedModel{{
		ID: 1, Title: "t",
		Locked:   []repCountLine{{"l1"}, {"l2"}},
		Secret:   []repCountLine{{"s1"}},
		ReadOnly: []repCountLine{{"r1"}, {"r2"}},
		Editable: []repCountLine{{"e1"}, {"e2"}},
	}}
	d := slicedriver.NewSliceDriver(&rows, nil)
	definition := form.NewForm[repLockedModel](d).FEID("rl").Operation("edit").Schema(
		components.NewInputResolvable[repLockedModel, string]("Title"),
		repeater.NewRepeaterResolvable[repLockedModel]("Locked").Disabled().
			Schema(components.NewInputResolvable[repLockedModel, string]("Text")),
		repeater.NewRepeaterResolvable[repLockedModel]("Secret").Hidden().
			Schema(components.NewInputResolvable[repLockedModel, string]("Text")),
		repeater.NewRepeaterResolvable[repLockedModel]("ReadOnly").
			Schema(components.NewInputResolvable[repLockedModel, string]("Text").ReadOnly()),
		repeater.NewRepeaterResolvable[repLockedModel]("Editable").Deletable().
			Schema(components.NewInputResolvable[repLockedModel, string]("Text")),
	)
	resolvable := form.NewFormResolvable("rl/{id}", definition).Action(func(ctx *ctxForm.FormSubmit[repLockedModel]) error {
		_, err := ctx.Save()
		return err
	})
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
	req := httptest.NewRequest(http.MethodGet, "/rl/1/form", nil)
	req.SetPathValue("id", "1")
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, req)
	var editableIDs []string
	for _, f := range checkpoint.FieldsArr {
		if r, ok := f.(*repeater.RepeaterConcrete); ok && r.GetName() == "Editable" {
			editableIDs = r.RepeaterStateItemIDs()
		}
	}

	// Change the title and remove the first editable row in the same save.
	meta, _ := json.Marshal(formstate.SubmissionMeta{
		Version:  formstate.SubmissionMetaProtocolVersion,
		Touched:  []string{"Title"},
		Commands: []formstate.StructuralCommand{{Type: "remove", Path: "Editable", ItemID: editableIDs[0]}},
	})
	values := url.Values{
		"Title":            {"changed"},
		"ReadOnly[0].Text": {"r1"}, "ReadOnly[1].Text": {"r2"},
		"Editable[0].Text": {"e1"}, "Editable[1].Text": {"e2"},
	}
	r := statefulFormRequest[repLockedModel](t, http.MethodPost, "/rl/1/form/action?feid=rl", checkpoint, cookies, "", values, nil, url.Values{form.MetaFieldName: {string(meta)}})
	r.Header.Set("HX-Request", "true")
	r.Header.Set("HX-Current-URL", "/rl/1/edit")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, r)
	if rec.Code != http.StatusOK {
		t.Fatalf("save: status %d, body %q", rec.Code, firstBodyLine(rec.Body.String()))
	}

	saved := rows[0]
	if saved.Title != "changed" {
		t.Fatalf("save did not run: %+v", saved)
	}
	if len(saved.Locked) != 2 || saved.Locked[1].Text != "l2" {
		t.Errorf("disabled repeater after save = %+v, want it unchanged", saved.Locked)
	}
	if len(saved.Secret) != 1 || saved.Secret[0].Text != "s1" {
		t.Errorf("hidden repeater after save = %+v, want it unchanged", saved.Secret)
	}
	if len(saved.ReadOnly) != 2 || saved.ReadOnly[1].Text != "r2" {
		t.Errorf("read-only repeater after save = %+v, want it unchanged", saved.ReadOnly)
	}
	if len(saved.Editable) != 1 || saved.Editable[0].Text != "e2" {
		t.Errorf("editable repeater after removing its first row = %+v, want [e2]", saved.Editable)
	}
}

type repCommentsModel struct {
	Comments []repCountComment
}

type repCountComment struct {
	Comment string
}

// Shaped like a settings form: a FillModel form (no driver) whose action
// replaces the stored list with ctx.FormModel(). A blank comment used to drop
// itself and every comment after it on the next save.
func TestFillModelRepeaterKeepsBlankItemsThroughFormModel(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[repCommentsModel]()
	viewdefaults.RegisterDefaultViews()
	stored := repCommentsModel{Comments: []repCountComment{{"a"}, {""}, {"c"}}}
	var saved *repCommentsModel
	definition := form.NewForm[repCommentsModel](nil).FEID("oc").
		FillModel(func(*ctxForm.FormSubmit[repCommentsModel]) (*repCommentsModel, error) {
			copied := stored
			return &copied, nil
		}).
		Schema(repeater.NewRepeaterResolvable[repCommentsModel]("Comments").Deletable().Reorderable().
			Schema(components.NewInputResolvable[repCommentsModel, string]("Comment")))
	resolvable := form.NewFormResolvable("oc", definition).Action(func(ctx *ctxForm.FormSubmit[repCommentsModel]) error {
		model, err := ctx.FormModel()
		saved = model
		return err
	})
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))

	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, httptest.NewRequest(http.MethodGet, "/oc/form", nil))
	// Submit what the browser would: one value per rendered card.
	values := url.Values{}
	for _, f := range checkpoint.FieldsArr {
		if r, ok := f.(*repeater.RepeaterConcrete); ok {
			for i := range r.RepeaterStateItemIDs() {
				values.Set(fmt.Sprintf("Comments[%d].Comment", i), stored.Comments[i].Comment)
			}
		}
	}
	r := statefulFormRequest[repCommentsModel](t, http.MethodPost, "/oc/form/action?feid=oc", checkpoint, cookies, "", values, nil, nil)
	r.Header.Set("HX-Request", "true")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, r)
	if rec.Code != http.StatusOK || saved == nil {
		t.Fatalf("action: status %d, body %q", rec.Code, firstBodyLine(rec.Body.String()))
	}
	if len(saved.Comments) != 3 || saved.Comments[2].Comment != "c" {
		t.Fatalf("form model comments = %+v, want %+v", saved.Comments, stored.Comments)
	}
}
