package form_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	"github.com/goiridium/iridium/bootstrap/resolvers"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/formstate"
	"github.com/goiridium/iridium/internal/registry"
	"github.com/goiridium/iridium/network/wrapper"
)

type kvPair = collections.Pair[string, string]

type kvModel struct {
	ID   uint
	Meta []kvPair
}

// kvHarness is an edit form with one key-value field, Meta, holding two pairs.
type kvHarness struct {
	rows       []kvModel
	resolvable *form.FormResolvable[kvModel]
	mux        *http.ServeMux
}

func newKVHarness(t *testing.T, configure func(*repeater.KeyValueResolvable[kvModel])) *kvHarness {
	t.Helper()
	configureStatefulForms(t)
	batch.RegisterUserType[kvModel]()
	viewdefaults.RegisterDefaultViews()
	h := &kvHarness{
		rows: []kvModel{{ID: 1, Meta: []kvPair{{Key: "colour", Value: "red"}, {Key: "size", Value: "L"}}}},
		mux:  http.NewServeMux(),
	}
	meta := repeater.NewKeyValue[kvModel]("Meta")
	if configure != nil {
		configure(meta)
	}
	definition := form.New[kvModel](slicedriver.New(&h.rows, nil)).
		ID("kv").
		Operation("edit").
		RerenderAfterSubmit().
		Schema(meta)
	h.resolvable = form.NewFormResolvable("kv/{id}", definition)
	form.RegisterRoutes(h.resolvable, wrapper.NewGeneralMux(h.mux))
	return h
}

func (h *kvHarness) render(t *testing.T) (*form.FormConcrete, []*http.Cookie, []string) {
	t.Helper()
	request := httptest.NewRequest(http.MethodGet, "/kv/1/form", nil)
	request.SetPathValue("id", "1")
	checkpoint, cookies := renderStatefulFormRequest(t, h.resolvable, request)
	return checkpoint, cookies, kvField(t, checkpoint).RepeaterStateItemIDs()
}

// request builds a save of the form with the given pairs, in their rendered
// order, and structural commands.
func (h *kvHarness) request(t *testing.T, checkpoint *form.FormConcrete, cookies []*http.Cookie, pairs []kvPair, commands ...formstate.StructuralCommand) *http.Request {
	t.Helper()
	submitted := url.Values{}
	for i, pair := range pairs {
		submitted.Set(fmt.Sprintf("Meta[%d].Key", i), pair.Key)
		submitted.Set(fmt.Sprintf("Meta[%d].Value", i), pair.Value)
	}
	var extra url.Values
	if len(commands) > 0 {
		meta, err := json.Marshal(formstate.SubmissionMeta{Version: formstate.SubmissionMetaProtocolVersion, Commands: commands})
		if err != nil {
			t.Fatal(err)
		}
		extra = url.Values{form.MetaFieldName: {string(meta)}}
	}
	request := statefulFormRequest[kvModel](t, http.MethodPost, "/kv/1/form/action?feid=kv", checkpoint, cookies, "", submitted, nil, extra)
	request.SetPathValue("id", "1")
	request.Header.Set("HX-Request", "true")
	request.Header.Set("HX-Current-URL", "/kv/1/edit")
	return request
}

func (h *kvHarness) save(t *testing.T, checkpoint *form.FormConcrete, cookies []*http.Cookie, pairs []kvPair, commands ...formstate.StructuralCommand) *form.FormConcrete {
	t.Helper()
	rerendered, err := registry.ResolveConcreteWithRequest[*form.FormResolvable[kvModel], *form.FormConcrete, *ctxform.FormSubmit[kvModel]](
		httptest.NewRecorder(), h.request(t, checkpoint, cookies, pairs, commands...), resolvers.FormResolverAction, h.resolvable,
	)
	if err != nil {
		t.Fatalf("save: %v", err)
	}
	return rerendered
}

func kvField(t *testing.T, concrete *form.FormConcrete) *repeater.KeyValueConcrete {
	t.Helper()
	for _, f := range concrete.FieldsArr {
		if kv, ok := f.(*repeater.KeyValueConcrete); ok {
			return kv
		}
	}
	t.Fatalf("the form has no key-value field: %#v", concrete.FieldsArr)
	return nil
}

// kvMessages returns the validation messages of each row's key input.
func kvKeyMessages(t *testing.T, concrete *form.FormConcrete) [][]string {
	t.Helper()
	var out [][]string
	for _, row := range kvField(t, concrete).GetFields() {
		inputs := row.(field.IFormLayout).GetFields()
		out = append(out, inputs[0].GetValidationMessages())
	}
	return out
}

func TestKeyValueSavesPairsInRowOrder(t *testing.T) {
	stored := []kvPair{{Key: "colour", Value: "red"}, {Key: "size", Value: "L"}}
	for name, tc := range map[string]struct {
		pairs    []kvPair
		commands func(ids []string) []formstate.StructuralCommand
		want     []kvPair
	}{
		"pairs edited": {
			pairs: []kvPair{{Key: "colour", Value: "blue"}, {Key: "fit", Value: "slim"}},
			want:  []kvPair{{Key: "colour", Value: "blue"}, {Key: "fit", Value: "slim"}},
		},
		"rows reordered": {
			pairs: stored,
			commands: func(ids []string) []formstate.StructuralCommand {
				return []formstate.StructuralCommand{{Type: formstate.StructuralCommandReorder, Path: "Meta", Order: []string{ids[1], ids[0]}}}
			},
			want: []kvPair{{Key: "size", Value: "L"}, {Key: "colour", Value: "red"}},
		},
		"first row removed": {
			pairs: stored,
			commands: func(ids []string) []formstate.StructuralCommand {
				return []formstate.StructuralCommand{{Type: formstate.StructuralCommandRemove, Path: "Meta", ItemID: ids[0]}}
			},
			want: []kvPair{{Key: "size", Value: "L"}},
		},
	} {
		t.Run(name, func(t *testing.T) {
			h := newKVHarness(t, func(kv *repeater.KeyValueResolvable[kvModel]) { kv.Reorderable() })
			checkpoint, cookies, ids := h.render(t)
			if len(ids) != 2 {
				t.Fatalf("rendered %d rows, want 2", len(ids))
			}
			var commands []formstate.StructuralCommand
			if tc.commands != nil {
				commands = tc.commands(ids)
			}
			h.save(t, checkpoint, cookies, tc.pairs, commands...)
			if got := h.rows[0].Meta; !reflect.DeepEqual(got, tc.want) {
				t.Fatalf("saved %+v, want %+v", got, tc.want)
			}
		})
	}
}

// An added row starts empty, and a row needs a key: the save is refused, with
// the message on the new row's key, until it has one.
func TestKeyValueRowNeedsAKey(t *testing.T) {
	h := newKVHarness(t, nil)
	checkpoint, cookies, _ := h.render(t)
	pairs := []kvPair{{Key: "colour", Value: "red"}, {Key: "size", Value: "L"}}
	rerendered := h.save(t, checkpoint, cookies, pairs, formstate.StructuralCommand{Type: formstate.StructuralCommandAdd, Path: "Meta"})
	messages := kvKeyMessages(t, rerendered)
	if len(messages) != 3 || len(messages[0]) != 0 || len(messages[1]) != 0 || len(messages[2]) == 0 {
		t.Fatalf("key messages = %q, want one on the third row only", messages)
	}
	if got := h.rows[0].Meta; len(got) != 2 {
		t.Fatalf("a row without a key was saved: %+v", got)
	}

	pairs = append(pairs, kvPair{Key: "fit", Value: "loose"})
	h.save(t, rerendered, cookies, pairs)
	want := []kvPair{{Key: "colour", Value: "red"}, {Key: "size", Value: "L"}, {Key: "fit", Value: "loose"}}
	if got := h.rows[0].Meta; !reflect.DeepEqual(got, want) {
		t.Fatalf("saved %+v, want %+v", got, want)
	}
}

// A key an earlier row uses is refused on the later row, so two rows can't
// save the same key. Two that look the same count as one: a zero-width space
// or an accent that is a character of its own let them through.
func TestKeyValueRefusesARepeatedKey(t *testing.T) {
	for name, tc := range map[string]struct {
		first, second string
		refused       bool
	}{
		"space around it":             {"colour", " colour ", true},
		"a zero-width space in it":    {"colour", "col\u200bour", true},
		"an accent of its own":        {"Caf\u00e9", "Cafe\u0301", true},
		"the same letter, unaccented": {"Caf\u00e9", "Cafe", false},
		"another number":              {"m\u00b2", "m2", false},
	} {
		t.Run(name, func(t *testing.T) {
			h := newKVHarness(t, nil)
			checkpoint, cookies, _ := h.render(t)
			pairs := []kvPair{{Key: tc.first, Value: "red"}, {Key: tc.second, Value: "blue"}}
			messages := kvKeyMessages(t, h.save(t, checkpoint, cookies, pairs))
			if len(messages) != 2 || len(messages[0]) != 0 {
				t.Fatalf("key messages = %q, want none on the first row", messages)
			}
			refused := len(messages[1]) == 1 && messages[1][0] == "This key is already used"
			if refused != tc.refused {
				t.Fatalf("key messages = %q, want the second row refused: %t", messages, tc.refused)
			}
			want := pairs
			if tc.refused {
				want = []kvPair{{Key: "colour", Value: "red"}, {Key: "size", Value: "L"}}
			}
			if got := h.rows[0].Meta; !reflect.DeepEqual(got, want) {
				t.Fatalf("saved %+q, want %+q", got, want)
			}
		})
	}
}

// Deletable(false) hides the remove button, and the server refuses a remove
// command a page sends anyway.
func TestKeyValueNotDeletableRefusesARemove(t *testing.T) {
	h := newKVHarness(t, func(kv *repeater.KeyValueResolvable[kvModel]) { kv.Deletable(false) })
	checkpoint, cookies, ids := h.render(t)
	if kvField(t, checkpoint).CanRemove() {
		t.Fatal("a key-value field with Deletable(false) offers to remove rows")
	}
	request := h.request(t, checkpoint, cookies, h.rows[0].Meta, formstate.StructuralCommand{Type: formstate.StructuralCommandRemove, Path: "Meta", ItemID: ids[0]})
	recorder := httptest.NewRecorder()
	h.mux.ServeHTTP(recorder, request)
	if recorder.Code < 400 || recorder.Code >= 500 {
		t.Fatalf("remove -> %d, want a 4xx refusal", recorder.Code)
	}
	if got := h.rows[0].Meta; len(got) != 2 {
		t.Fatalf("a refused remove reached the driver: %+v", got)
	}
}
