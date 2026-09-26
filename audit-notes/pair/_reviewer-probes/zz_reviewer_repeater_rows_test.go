package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"
	"time"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/layout/repeater"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type rvRow struct {
	ID         uint
	Note       string
	CreatedAt  time.Time
	ArchivedAt *time.Time
	Secret     string `form:"-"`
}

type rvRowsModel struct {
	ID    uint
	Name  string
	Items []rvRow
}

// Reviewer probe: repeater rows keep the row fields the repeater does not show?
func TestReviewerRepeaterRowsKeepUnshownFields(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[rvRowsModel]()
	viewdefaults.RegisterDefaultViews()
	created := time.Date(2026, 3, 1, 12, 0, 0, 123456789, time.UTC)
	rows := []rvRowsModel{{
		ID:   1,
		Name: "old",
		Items: []rvRow{
			{ID: 11, Note: "a", CreatedAt: created, Secret: "s1"},
			{ID: 12, Note: "b", CreatedAt: created, Secret: "s2"},
		},
	}}
	d := slicedriver.NewSliceDriver(&rows, nil)
	definition := form.NewForm[rvRowsModel](d).FEID("rows").Operation("edit").Schema(
		components.NewInputResolvable[rvRowsModel, string]("Name"),
		repeater.NewRepeaterResolvable[rvRowsModel]("Items").Deletable().
			Schema(components.NewInputResolvable[rvRowsModel, string]("Note")),
	)
	resolvable := form.NewFormResolvable("rows/{id}", definition)
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
	req := httptest.NewRequest(http.MethodGet, "/rows/1/form", nil)
	req.SetPathValue("id", "1")
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, req)

	submitted := url.Values{"Name": {"new"}, "Items[0].Note": {"a"}, "Items[1].Note": {"b"}}
	r := statefulFormRequest[rvRowsModel](t, http.MethodPost, "/rows/1/form/action?feid=rows", checkpoint, cookies, "", submitted, []string{"Name"}, nil)
	r.Header.Set("HX-Request", "true")
	r.Header.Set("HX-Current-URL", "/rows/1/edit")
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, r)
	if rec.Code != http.StatusOK {
		t.Fatalf("save: status %d (%s)", rec.Code, firstBodyLine(rec.Body.String()))
	}
	got := rows[0]
	t.Logf("saved: %+v", got)
	if got.Name != "new" {
		t.Fatalf("name not saved")
	}
	for i, row := range got.Items {
		if row.ID != uint(11+i) || !row.CreatedAt.Equal(created) || row.Secret == "" || row.ArchivedAt != nil {
			t.Errorf("row %d lost unshown fields: %+v", i, row)
		}
	}
}
