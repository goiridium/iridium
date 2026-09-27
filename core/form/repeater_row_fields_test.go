package form_test

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/iridiumgo/iridium/bootstrap"
	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/bootstrap/resolvers"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/layout/repeater"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/formstate"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type keptRow struct {
	ID         uint
	Note       string
	CreatedAt  time.Time
	ArchivedAt *time.Time
	Secret     string `form:"-"`
}

type keptRowsModel struct {
	ID    uint
	Name  string
	Items []keptRow
}

var keptRowCreated = time.Date(2026, 3, 1, 12, 0, 0, 123456789, time.UTC)

func storedRow(id uint, note, secret string) keptRow {
	return keptRow{ID: id, Note: note, CreatedAt: keptRowCreated, Secret: secret}
}

// keptRowsHarness is an edit form whose repeater shows only each row's Note.
type keptRowsHarness struct {
	rows       []keptRowsModel
	resolvable *form.FormResolvable[keptRowsModel]
	mux        *http.ServeMux
}

func newKeptRowsHarness(t *testing.T) *keptRowsHarness {
	t.Helper()
	configureStatefulForms(t)
	batch.RegisterUserType[keptRowsModel]()
	viewdefaults.RegisterDefaultViews()
	h := &keptRowsHarness{
		rows: []keptRowsModel{{ID: 1, Name: "old", Items: []keptRow{storedRow(11, "a", "s1"), storedRow(12, "b", "s2")}}},
		mux:  http.NewServeMux(),
	}
	definition := form.NewForm[keptRowsModel](slicedriver.NewSliceDriver(&h.rows, nil)).
		FEID("kept-rows").
		Operation("edit").
		RerenderAfterSubmit().
		Schema(
			components.NewInputResolvable[keptRowsModel, string]("Name"),
			repeater.NewRepeaterResolvable[keptRowsModel]("Items").Deletable().Reorderable().Duplicable().
				Schema(components.NewInputResolvable[keptRowsModel, string]("Note")),
		)
	h.resolvable = form.NewFormResolvable("kept-rows/{id}", definition)
	form.RegisterRoutes(h.resolvable, wrapper.NewGeneralMux(h.mux))
	return h
}

func (h *keptRowsHarness) render(t *testing.T) (*form.FormConcrete, []*http.Cookie, []string) {
	t.Helper()
	request := httptest.NewRequest(http.MethodGet, "/kept-rows/1/form", nil)
	request.SetPathValue("id", "1")
	checkpoint, cookies := renderStatefulFormRequest(t, h.resolvable, request)
	return checkpoint, cookies, keptRowItemIDs(checkpoint)
}

func keptRowItemIDs(checkpoint *form.FormConcrete) []string {
	for _, f := range checkpoint.FieldsArr {
		if r, ok := f.(*repeater.RepeaterConcrete); ok {
			return r.RepeaterStateItemIDs()
		}
	}
	return nil
}

// save submits the form as rendered, with a new name and the given
// structural commands, and returns the rerendered form.
func (h *keptRowsHarness) save(t *testing.T, checkpoint *form.FormConcrete, cookies []*http.Cookie, notes []string, commands ...formstate.StructuralCommand) *form.FormConcrete {
	t.Helper()
	submitted := url.Values{"Name": {"new"}}
	for index, note := range notes {
		submitted.Set("Items["+string(rune('0'+index))+"].Note", note)
	}
	var extra url.Values
	if len(commands) > 0 {
		meta, err := json.Marshal(formstate.SubmissionMeta{Version: formstate.SubmissionMetaProtocolVersion, Commands: commands})
		if err != nil {
			t.Fatal(err)
		}
		extra = url.Values{form.MetaFieldName: {string(meta)}}
	}
	request := statefulFormRequest[keptRowsModel](t, http.MethodPost, "/kept-rows/1/form/action?feid=kept-rows", checkpoint, cookies, "", submitted, nil, extra)
	request.SetPathValue("id", "1")
	request.Header.Set("HX-Request", "true")
	request.Header.Set("HX-Current-URL", "/kept-rows/1/edit")
	rerendered, err := bootstrap.ResolveConcreteWithRequest[*form.FormResolvable[keptRowsModel], *form.FormConcrete, *ctxForm.FormSubmit[keptRowsModel]](
		httptest.NewRecorder(), request, resolvers.FormResolverAction, h.resolvable,
	)
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	return rerendered
}

func expectRows(t *testing.T, got, want []keptRow) {
	t.Helper()
	if len(got) != len(want) {
		t.Fatalf("saved %d rows %+v, want %+v", len(got), got, want)
	}
	for index := range want {
		g, w := got[index], want[index]
		if g.ID != w.ID || g.Note != w.Note || !g.CreatedAt.Equal(w.CreatedAt) || g.Secret != w.Secret || g.ArchivedAt != nil {
			t.Errorf("row %d = %+v, want %+v", index, g, w)
		}
	}
}

// A repeater's rows were rebuilt from the draft alone, so every row field the
// repeater does not show (the row's own ID, timestamps, fields tagged
// `form:"-"`) was lost on every save, even one that only changed another
// field. Each row loaded from the record now starts from that record row;
// added and duplicated rows start empty.
func TestRepeaterRowsKeepTheFieldsTheRepeaterDoesNotShow(t *testing.T) {
	zero := func(note string) keptRow { return keptRow{Note: note} }
	for name, tc := range map[string]struct {
		notes    []string
		commands func(ids []string) []formstate.StructuralCommand
		want     []keptRow
	}{
		"another field changed": {
			notes: []string{"a", "b"},
			want:  []keptRow{storedRow(11, "a", "s1"), storedRow(12, "b", "s2")},
		},
		"a row edited": {
			notes: []string{"a", "b2"},
			want:  []keptRow{storedRow(11, "a", "s1"), storedRow(12, "b2", "s2")},
		},
		"first row removed": {
			notes: []string{"a", "b"},
			commands: func(ids []string) []formstate.StructuralCommand {
				return []formstate.StructuralCommand{{Type: formstate.StructuralCommandRemove, Path: "Items", ItemID: ids[0]}}
			},
			want: []keptRow{storedRow(12, "b", "s2")},
		},
		"rows reordered": {
			notes: []string{"a", "b"},
			commands: func(ids []string) []formstate.StructuralCommand {
				return []formstate.StructuralCommand{{Type: formstate.StructuralCommandReorder, Path: "Items", Order: []string{ids[1], ids[0]}}}
			},
			want: []keptRow{storedRow(12, "b", "s2"), storedRow(11, "a", "s1")},
		},
		"row duplicated": {
			notes: []string{"a", "b"},
			commands: func(ids []string) []formstate.StructuralCommand {
				return []formstate.StructuralCommand{{Type: formstate.StructuralCommandDuplicate, Path: "Items", ItemID: ids[0]}}
			},
			want: []keptRow{storedRow(11, "a", "s1"), zero("a"), storedRow(12, "b", "s2")},
		},
		"row added": {
			notes: []string{"a", "b"},
			commands: func([]string) []formstate.StructuralCommand {
				return []formstate.StructuralCommand{{Type: formstate.StructuralCommandAdd, Path: "Items"}}
			},
			want: []keptRow{storedRow(11, "a", "s1"), storedRow(12, "b", "s2"), zero("")},
		},
	} {
		t.Run(name, func(t *testing.T) {
			h := newKeptRowsHarness(t)
			checkpoint, cookies, ids := h.render(t)
			var commands []formstate.StructuralCommand
			if tc.commands != nil {
				commands = tc.commands(ids)
			}
			h.save(t, checkpoint, cookies, tc.notes, commands...)
			if h.rows[0].Name != "new" {
				t.Fatalf("the name was not saved: %+v", h.rows[0])
			}
			expectRows(t, h.rows[0].Items, tc.want)
		})
	}
}

// A row keeps its own stored fields when the record's rows changed between
// the render and the save (another user removed the first row), and after an
// earlier save from the same open form.
func TestRepeaterRowsFollowTheirRecordRow(t *testing.T) {
	t.Run("rows changed meanwhile", func(t *testing.T) {
		h := newKeptRowsHarness(t)
		checkpoint, cookies, _ := h.render(t)
		h.rows[0].Items = h.rows[0].Items[1:]
		h.save(t, checkpoint, cookies, []string{"a", "b"})
		expectRows(t, h.rows[0].Items, []keptRow{{Note: "a"}, storedRow(12, "b", "s2")})
	})
	t.Run("second save from the same form", func(t *testing.T) {
		h := newKeptRowsHarness(t)
		checkpoint, cookies, ids := h.render(t)
		rerendered := h.save(t, checkpoint, cookies, []string{"a", "b"},
			formstate.StructuralCommand{Type: formstate.StructuralCommandRemove, Path: "Items", ItemID: ids[0]})
		expectRows(t, h.rows[0].Items, []keptRow{storedRow(12, "b", "s2")})
		h.save(t, rerendered, cookies, []string{"b2"})
		expectRows(t, h.rows[0].Items, []keptRow{storedRow(12, "b2", "s2")})
	})
}

// A repeater's item IDs are in the page. The fingerprint of each row's key
// they carry must not give the key away: trying every small integer against
// a plain hash would recover row IDs the form never shows.
func TestRepeaterItemIDsDoNotRevealRowKeys(t *testing.T) {
	h := newKeptRowsHarness(t)
	_, _, ids := h.render(t)
	if len(ids) != 2 {
		t.Fatalf("item IDs = %v", ids)
	}
	for key := range 10000 {
		sum := sha256.Sum256([]byte(strconv.Itoa(key)))
		plain := hex.EncodeToString(sum[:8])
		for _, id := range ids {
			if strings.Contains(id, plain) {
				t.Fatalf("item ID %q reveals row key %d", id, key)
			}
		}
	}
}

type keylessRow struct {
	Note      string
	CreatedAt time.Time
}

type keylessRowsModel struct {
	ID    uint
	Items []keylessRow
}

// Rows without a key of their own are found by position, so after a save
// from a form that stays open (rows removed, so positions moved), the next
// save must still find each row's stored fields.
func TestKeylessRepeaterRowsKeepTheirFieldsAcrossSaves(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[keylessRowsModel]()
	viewdefaults.RegisterDefaultViews()
	earlier := keptRowCreated.Add(-time.Hour)
	rows := []keylessRowsModel{{ID: 1, Items: []keylessRow{{"a", earlier}, {"b", keptRowCreated}}}}
	definition := form.NewForm[keylessRowsModel](slicedriver.NewSliceDriver(&rows, nil)).
		FEID("keyless").
		Operation("edit").
		RerenderAfterSubmit().
		Schema(repeater.NewRepeaterResolvable[keylessRowsModel]("Items").Deletable().
			Schema(components.NewInputResolvable[keylessRowsModel, string]("Note")))
	resolvable := form.NewFormResolvable("keyless/{id}", definition)

	save := func(checkpoint *form.FormConcrete, cookies []*http.Cookie, submitted url.Values, commands ...formstate.StructuralCommand) *form.FormConcrete {
		t.Helper()
		var extra url.Values
		if len(commands) > 0 {
			meta, _ := json.Marshal(formstate.SubmissionMeta{Version: formstate.SubmissionMetaProtocolVersion, Commands: commands})
			extra = url.Values{form.MetaFieldName: {string(meta)}}
		}
		request := statefulFormRequest[keylessRowsModel](t, http.MethodPost, "/keyless/1/form/action?feid=keyless", checkpoint, cookies, "", submitted, nil, extra)
		request.SetPathValue("id", "1")
		request.Header.Set("HX-Request", "true")
		request.Header.Set("HX-Current-URL", "/keyless/1/edit")
		rerendered, err := bootstrap.ResolveConcreteWithRequest[*form.FormResolvable[keylessRowsModel], *form.FormConcrete, *ctxForm.FormSubmit[keylessRowsModel]](
			httptest.NewRecorder(), request, resolvers.FormResolverAction, resolvable,
		)
		if err != nil {
			t.Fatalf("save: %v", err)
		}
		return rerendered
	}

	initial := httptest.NewRequest(http.MethodGet, "/keyless/1/form", nil)
	initial.SetPathValue("id", "1")
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)
	ids := keylessItemIDs(checkpoint)
	rerendered := save(checkpoint, cookies, url.Values{"Items[0].Note": {"a"}, "Items[1].Note": {"b"}},
		formstate.StructuralCommand{Type: formstate.StructuralCommandRemove, Path: "Items", ItemID: ids[0]})
	if got := rows[0].Items; len(got) != 1 || got[0].Note != "b" || !got[0].CreatedAt.Equal(keptRowCreated) {
		t.Fatalf("after the first save: %+v", got)
	}
	save(rerendered, cookies, url.Values{"Items[0].Note": {"b2"}})
	if got := rows[0].Items; len(got) != 1 || got[0].Note != "b2" || !got[0].CreatedAt.Equal(keptRowCreated) {
		t.Fatalf("after the second save: %+v, want the row's CreatedAt kept", got)
	}
}

func keylessItemIDs(checkpoint *form.FormConcrete) []string {
	for _, f := range checkpoint.FieldsArr {
		if r, ok := f.(*repeater.RepeaterConcrete); ok {
			return r.RepeaterStateItemIDs()
		}
	}
	return nil
}
