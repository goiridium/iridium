package form_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/layout/repeater"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/formstate"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type pathLine struct {
	Note string
}

type pathArchive struct {
	Items []pathLine
}

type pathModel struct {
	ID      uint
	Items   []pathLine
	Archive pathArchive
}

// A repeater's rows are moved by matching their data paths. "Items" must not
// match the rows of another repeater whose path merely ends in ".Items".
func TestRemovingARepeaterRowLeavesASameNamedNestedRepeaterAlone(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[pathModel]()
	viewdefaults.RegisterDefaultViews()
	rows := []pathModel{{
		ID:      1,
		Items:   []pathLine{{"current a"}, {"current b"}},
		Archive: pathArchive{Items: []pathLine{{"archived a"}, {"archived b"}}},
	}}
	d := slicedriver.NewSliceDriver(&rows, nil)
	definition := form.NewForm[pathModel](d).FEID("paths").Operation("edit").Schema(
		repeater.NewRepeaterResolvable[pathModel]("Items").Deletable().
			Schema(components.NewInputResolvable[pathModel, string]("Note")),
		repeater.NewRepeaterResolvable[pathModel]("Archive.Items").Deletable().
			Schema(components.NewInputResolvable[pathModel, string]("Note")),
	)
	resolvable := form.NewFormResolvable("paths/{id}", definition)
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
	req := httptest.NewRequest(http.MethodGet, "/paths/1/form", nil)
	req.SetPathValue("id", "1")
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, req)

	var itemIDs []string
	for _, f := range checkpoint.FieldsArr {
		if r, ok := f.(*repeater.RepeaterConcrete); ok && r.RepeaterStatePath() == "Items" {
			itemIDs = r.RepeaterStateItemIDs()
		}
	}
	if len(itemIDs) != 2 {
		t.Fatalf("expected two Items rows, got %v", itemIDs)
	}
	submitted := url.Values{
		"Items[0].Note": {"current a"}, "Items[1].Note": {"current b"},
		"Archive.Items[0].Note": {"archived a"}, "Archive.Items[1].Note": {"archived b"},
	}
	meta, _ := json.Marshal(formstate.SubmissionMeta{
		Version:  formstate.SubmissionMetaProtocolVersion,
		Commands: []formstate.StructuralCommand{{Type: "remove", Path: "Items", ItemID: itemIDs[0]}},
	})
	r := statefulFormRequest[pathModel](t, http.MethodPost, "/paths/1/form/action?feid=paths", checkpoint, cookies, "", submitted, nil, url.Values{form.MetaFieldName: {string(meta)}})
	r.Header.Set("HX-Request", "true")
	r.Header.Set("HX-Current-URL", "/paths/1/edit")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, r)
	if rec.Code != http.StatusOK {
		t.Fatalf("remove: status %d (%s)", rec.Code, firstBodyLine(rec.Body.String()))
	}
	got := rows[0]
	if len(got.Items) != 1 || got.Items[0].Note != "current b" {
		t.Fatalf("Items after removing its first row = %+v", got.Items)
	}
	if len(got.Archive.Items) != 2 || got.Archive.Items[0].Note != "archived a" || got.Archive.Items[1].Note != "archived b" {
		t.Fatalf("removing an Items row changed Archive.Items: %+v", got.Archive.Items)
	}
}
