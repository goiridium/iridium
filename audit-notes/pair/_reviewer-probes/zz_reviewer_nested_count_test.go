package form_test

import (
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
	"github.com/iridiumgo/iridium/network/wrapper"
)

type rvCountLine struct {
	Note string
}

type rvCountArchive struct {
	Items []rvCountLine
}

type rvCountModel struct {
	ID      uint
	Name    string
	Items   []rvCountLine
	Archive rvCountArchive
}

// Reviewer probe: the first render counts "Items" cards from the draft's
// highest index; does a nested "Archive.Items" with more rows inflate it?
func TestReviewerNestedSameNamedRepeaterDoesNotInflateCount(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[rvCountModel]()
	viewdefaults.RegisterDefaultViews()
	rows := []rvCountModel{{
		ID:      1,
		Name:    "old",
		Items:   []rvCountLine{{"current a"}},
		Archive: rvCountArchive{Items: []rvCountLine{{"archived a"}, {"archived b"}, {"archived c"}}},
	}}
	d := slicedriver.NewSliceDriver(&rows, nil)
	definition := form.NewForm[rvCountModel](d).FEID("counts").Operation("edit").Schema(
		components.NewInputResolvable[rvCountModel, string]("Name"),
		repeater.NewRepeaterResolvable[rvCountModel]("Items").Deletable().
			Schema(components.NewInputResolvable[rvCountModel, string]("Note")),
		repeater.NewRepeaterResolvable[rvCountModel]("Archive.Items").Deletable().
			Schema(components.NewInputResolvable[rvCountModel, string]("Note")),
	)
	resolvable := form.NewFormResolvable("counts/{id}", definition)
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
	req := httptest.NewRequest(http.MethodGet, "/counts/1/form", nil)
	req.SetPathValue("id", "1")
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, req)

	var itemIDs []string
	for _, f := range checkpoint.FieldsArr {
		if r, ok := f.(*repeater.RepeaterConcrete); ok && r.RepeaterStatePath() == "Items" {
			itemIDs = r.RepeaterStateItemIDs()
		}
	}
	t.Logf("Items rendered %d cards", len(itemIDs))
	if len(itemIDs) != 1 {
		t.Errorf("Items has 1 row but rendered %d cards", len(itemIDs))
	}

	submitted := url.Values{"Name": {"new"}, "Archive.Items[0].Note": {"archived a"},
		"Archive.Items[1].Note": {"archived b"}, "Archive.Items[2].Note": {"archived c"}}
	for i := range itemIDs {
		key := "Items[" + string(rune('0'+i)) + "].Note"
		if i == 0 {
			submitted[key] = []string{"current a"}
		} else {
			submitted[key] = []string{""}
		}
	}
	r := statefulFormRequest[rvCountModel](t, http.MethodPost, "/counts/1/form/action?feid=counts", checkpoint, cookies, "", submitted, []string{"Name"}, nil)
	r.Header.Set("HX-Request", "true")
	r.Header.Set("HX-Current-URL", "/counts/1/edit")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, r)
	if rec.Code != http.StatusOK {
		t.Fatalf("save: status %d (%s)", rec.Code, firstBodyLine(rec.Body.String()))
	}
	got := rows[0]
	t.Logf("saved Items: %+v", got.Items)
	if len(got.Items) != 1 {
		t.Errorf("saving Name changed Items from 1 row to %d: %+v", len(got.Items), got.Items)
	}
}
