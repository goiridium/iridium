package form_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/formstate"
	"github.com/goiridium/iridium/network/wrapper"
)

type repCmdItem struct {
	Comment string
}
type repCmdFolder struct {
	Enabled bool
	Path    string
}
type repCmdModel struct {
	ID       uint
	Comments []repCmdItem
	Folders  [2]repCmdFolder
}

// Covers the common repeater shapes (a Deletable+Reorderable slice, and a
// FixedCount(2) repeater backed by a Go array). A command that no page sends
// must be rejected with a 4xx on every form route, never a panic or 5xx. One
// that a page could have sent, but that isn't allowed (any more), refuses a
// save, and is left out of a live update or refresh. None must reach the
// driver; valid commands still succeed.
func TestRepeaterStructuralCommandsRejectForgedIntent(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[repCmdModel]()
	viewdefaults.RegisterDefaultViews()
	rows := []repCmdModel{{ID: 1, Comments: []repCmdItem{{"a"}, {"b"}, {"c"}}, Folders: [2]repCmdFolder{{true, "/x"}, {false, "/y"}}}}
	d := slicedriver.New(&rows, nil)
	definition := form.New[repCmdModel](d).ID("rp").Operation("edit").Schema(
		repeater.NewRepeater[repCmdModel]("Comments").Deletable().Reorderable().
			Schema(fields.NewInput[repCmdModel]("Comment")),
		repeater.NewRepeater[repCmdModel]("Folders").FixedCount(2).
			Schema(fields.NewSwitch[repCmdModel]("Enabled"), fields.NewInput[repCmdModel]("Path")),
	)
	resolvable := form.NewFormResolvable("rp/{id}", definition).Action(func(ctx *ctxform.FormSubmit[repCmdModel]) error {
		_, err := ctx.Save()
		return err
	})
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
	req := httptest.NewRequest(http.MethodGet, "/rp/1/form", nil)
	req.SetPathValue("id", "1")
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, req)
	var ids []string
	for _, f := range checkpoint.FieldsArr {
		if r, ok := f.(*repeater.RepeaterConcrete); ok {
			ids = append(ids, r.RepeaterStateItemIDs()...)
		}
	}
	base := url.Values{
		"Comments[0].Comment": {"a"}, "Comments[1].Comment": {"b"}, "Comments[2].Comment": {"c"},
		"Folders[0].Enabled": {"true"}, "Folders[0].Path": {"/x"}, "Folders[1].Enabled": {"false"}, "Folders[1].Path": {"/y"},
	}
	cid := ids[0]
	fid := ids[3]
	notAllowed := map[string]bool{
		"remove unknown": true, "remove fixed": true, "reorder missing": true, "reorder fixed": true, "remove all then more": true,
	}
	cmds := map[string][]formstate.StructuralCommand{
		"remove unknown":       {{Type: "remove", Path: "Comments", ItemID: "nope"}},
		"remove fixed":         {{Type: "remove", Path: "Folders", ItemID: fid}},
		"add fixed":            {{Type: "add", Path: "Folders", NewItemID: "new1"}},
		"duplicate nondup":     {{Type: "duplicate", Path: "Comments", ItemID: cid, NewItemID: "dup1"}},
		"reorder dup ids":      {{Type: "reorder", Path: "Comments", Order: []string{cid, cid, cid}}},
		"reorder missing":      {{Type: "reorder", Path: "Comments", Order: []string{cid}}},
		"reorder fixed":        {{Type: "reorder", Path: "Folders", Order: []string{ids[4], ids[3]}}},
		"move out of range":    {{Type: "reorder", Path: "Comments", ItemID: cid, From: 0, To: 99}},
		"unknown path":         {{Type: "remove", Path: "Nope", ItemID: cid}},
		"non repeater path":    {{Type: "remove", Path: "Comments[0].Comment", ItemID: cid}},
		"remove all then more": {{Type: "remove", Path: "Comments", ItemID: ids[0]}, {Type: "remove", Path: "Comments", ItemID: ids[1]}, {Type: "remove", Path: "Comments", ItemID: ids[2]}, {Type: "remove", Path: "Comments", ItemID: ids[2]}},
		"add reuse id":         {{Type: "add", Path: "Comments", NewItemID: cid}},
		"bad type":             {{Type: "explode", Path: "Comments", ItemID: cid}},
	}
	for name, c := range cmds {
		for _, route := range []string{"/rp/1/form/live", "/rp/1/form/action", "/rp/1/form"} {
			meta, _ := json.Marshal(formstate.SubmissionMeta{Version: formstate.SubmissionMetaProtocolVersion, Commands: c})
			r := statefulFormRequest[repCmdModel](t, http.MethodPost, route+"?feid=rp", checkpoint, cookies, "", base, nil, url.Values{form.MetaFieldName: {string(meta)}})
			r.Header.Set("HX-Request", "true")
			r.Header.Set("HX-Current-URL", "/rp/1/edit")
			r.Header.Set("X-Iridium-Field", c[0].Path)
			rec := httptest.NewRecorder()
			func() {
				defer func() {
					if p := recover(); p != nil {
						t.Errorf("%s %s PANIC %v", name, route, p)
					}
				}()
				mux.ServeHTTP(rec, r)
			}()
			if notAllowed[name] && route != "/rp/1/form/action" {
				if rec.Code != http.StatusOK {
					t.Errorf("%s %s -> %d, want the form without the change (body %q)", name, route, rec.Code, firstBodyLine(rec.Body.String()))
				}
				continue
			}
			if rec.Code < 400 || rec.Code >= 500 {
				t.Errorf("%s %s -> %d, want a 4xx rejection (body %q)", name, route, rec.Code, firstBodyLine(rec.Body.String()))
			}
		}
	}
	if got := rows[0]; len(got.Comments) != 3 || got.Folders[0].Path != "/x" || got.Folders[1].Path != "/y" {
		t.Fatalf("a rejected structural command reached the driver: %+v", got)
	}

	// Control: a legitimate remove is accepted and saved.
	meta, _ := json.Marshal(formstate.SubmissionMeta{Version: formstate.SubmissionMetaProtocolVersion, Commands: []formstate.StructuralCommand{{Type: "remove", Path: "Comments", ItemID: cid}}})
	r := statefulFormRequest[repCmdModel](t, http.MethodPost, "/rp/1/form/action?feid=rp", checkpoint, cookies, "", base, nil, url.Values{form.MetaFieldName: {string(meta)}})
	r.Header.Set("HX-Request", "true")
	r.Header.Set("HX-Current-URL", "/rp/1/edit")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, r)
	if rec.Code != http.StatusOK || len(rows[0].Comments) != 2 || rows[0].Comments[0].Comment != "b" {
		t.Fatalf("valid remove: status %d, comments %+v", rec.Code, rows[0].Comments)
	}
}
