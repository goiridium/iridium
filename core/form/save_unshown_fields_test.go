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
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
)

// unshownAmount keeps its state in unexported fields, like decimal.Decimal.
type unshownAmount struct {
	cents int64
}

type unshownAddress struct {
	Street string
	Geo    unshownAmount
}

type unshownFieldsModel struct {
	ID         uint
	Name       string
	ArchivedAt *time.Time
	CreatedAt  time.Time
	Balance    unshownAmount
	Secret     string `form:"-"`
	Address    unshownAddress
}

// An edit form only shows some of the record's fields. Saving it must leave
// every other field exactly as stored: they used to be re-encoded through
// form values, so a nil *time.Time became year 1, a field tagged `form:"-"`
// and a struct keeping its value in unexported fields (a decimal) became
// zero, and timestamps lost their sub-millisecond part.
func TestSavingAnEditFormKeepsFieldsItDoesNotShow(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[unshownFieldsModel]()
	viewdefaults.RegisterDefaultViews()

	created := time.Date(2026, 3, 1, 12, 0, 0, 123456789, time.UTC)
	rows := []unshownFieldsModel{{
		ID:        1,
		Name:      "old",
		CreatedAt: created,
		Balance:   unshownAmount{cents: 12345},
		Secret:    "hash",
		Address:   unshownAddress{Street: "Main", Geo: unshownAmount{cents: 7}},
	}}
	definition := form.NewForm[unshownFieldsModel](slicedriver.NewSliceDriver(&rows, nil)).
		FEID("unshown").
		Operation("edit").
		Schema(
			components.NewInputResolvable[unshownFieldsModel, string]("Name"),
			components.NewInputResolvable[unshownFieldsModel, string]("Address.Street"),
		)
	resolvable := form.NewFormResolvable("unshown/{id}", definition)
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))

	initial := httptest.NewRequest(http.MethodGet, "/unshown/1/form", nil)
	initial.SetPathValue("id", "1")
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)
	request := statefulFormRequest[unshownFieldsModel](t, http.MethodPost, "/unshown/1/form/action?feid=unshown", checkpoint, cookies, "",
		url.Values{"Name": {"new"}, "Address.Street": {"High"}}, []string{"Name", "Address.Street"}, nil)
	request.Header.Set("HX-Request", "true")
	request.Header.Set("HX-Current-URL", "/unshown/1/edit")
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	if response.Code != http.StatusOK {
		t.Fatalf("save: status %d, body %q", response.Code, firstBodyLine(response.Body.String()))
	}

	saved := rows[0]
	if saved.Name != "new" || saved.Address.Street != "High" {
		t.Fatalf("the shown fields were not saved: %+v", saved)
	}
	if saved.ArchivedAt != nil {
		t.Errorf("ArchivedAt = %v, want nil", saved.ArchivedAt)
	}
	if !saved.CreatedAt.Equal(created) {
		t.Errorf("CreatedAt = %v, want %v", saved.CreatedAt, created)
	}
	if saved.Balance.cents != 12345 {
		t.Errorf("Balance = %+v, want 12345 cents", saved.Balance)
	}
	if saved.Secret != "hash" {
		t.Errorf("Secret = %q, want it unchanged", saved.Secret)
	}
	if saved.Address.Geo.cents != 7 {
		t.Errorf("Address.Geo = %+v, want 7 cents", saved.Address.Geo)
	}
}
