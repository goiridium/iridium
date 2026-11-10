package form_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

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

type lockedCopyRow struct {
	ID         uint
	Note       string
	Total      string
	Status     string
	ApprovedBy string
	Cost       string
}

type lockedCopyModel struct {
	ID    uint
	Items []lockedCopyRow
}

// Duplicating a repeater row copied every value of the row into the new one,
// the fields the user can't change included, and the new row was saved with
// them: a user could make a new approved row by duplicating one someone
// allowed to approve had approved. A duplicated row now copies what a save
// takes from the draft for a loaded row (the fields the user may change, and
// read-only Dehydrated ones, which the server computes from the row); hidden,
// disabled and other read-only fields start as in an added row.
func TestDuplicatedRowDoesNotCopyFieldsTheUserCannotChange(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[lockedCopyModel]()
	viewdefaults.RegisterDefaultViews()
	stored := lockedCopyRow{ID: 11, Note: "a", Total: "10.00", Status: "approved", ApprovedBy: "manager", Cost: "9.99"}
	rows := []lockedCopyModel{{ID: 1, Items: []lockedCopyRow{stored}}}
	definition := form.NewForm[lockedCopyModel](slicedriver.NewSliceDriver(&rows, nil)).
		FEID("locked-copy").
		Operation("edit").
		Schema(
			repeater.NewRepeaterResolvable[lockedCopyModel]("Items").Duplicable().Schema(
				components.NewInputResolvable[lockedCopyModel, string]("Note"),
				components.NewInputResolvable[lockedCopyModel, string]("Total").ReadOnly().Dehydrated(),
				components.NewInputResolvable[lockedCopyModel, string]("Status").Disabled(),
				components.NewInputResolvable[lockedCopyModel, string]("ApprovedBy").ReadOnly(),
				components.NewInputResolvable[lockedCopyModel, string]("Cost").Hidden(),
			),
		)
	resolvable := form.NewFormResolvable("locked-copy/{id}", definition)
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))

	request := httptest.NewRequest(http.MethodGet, "/locked-copy/1/form", nil)
	request.SetPathValue("id", "1")
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, request)
	var ids []string
	for _, f := range checkpoint.FieldsArr {
		if r, ok := f.(*repeater.RepeaterConcrete); ok {
			ids = r.RepeaterStateItemIDs()
		}
	}
	if len(ids) != 1 {
		t.Fatalf("item IDs = %v", ids)
	}

	meta, err := json.Marshal(formstate.SubmissionMeta{
		Version:  formstate.SubmissionMetaProtocolVersion,
		Commands: []formstate.StructuralCommand{{Type: formstate.StructuralCommandDuplicate, Path: "Items", ItemID: ids[0]}},
	})
	if err != nil {
		t.Fatal(err)
	}
	save := statefulFormRequest[lockedCopyModel](t, http.MethodPost, "/locked-copy/1/form/action?feid=locked-copy", checkpoint, cookies, "",
		url.Values{"Items[0].Note": {"a"}}, nil, url.Values{form.MetaFieldName: {string(meta)}})
	save.SetPathValue("id", "1")
	save.Header.Set("HX-Request", "true")
	save.Header.Set("HX-Current-URL", "/locked-copy/1/edit")
	if _, err := bootstrap.ResolveConcreteWithRequest[*form.FormResolvable[lockedCopyModel], *form.FormConcrete, *ctxForm.FormSubmit[lockedCopyModel]](
		httptest.NewRecorder(), save, resolvers.FormResolverAction, resolvable,
	); err != nil {
		t.Fatalf("save: %v", err)
	}

	items := rows[0].Items
	if len(items) != 2 {
		t.Fatalf("saved rows = %+v", items)
	}
	if items[0] != stored {
		t.Errorf("the source row changed: %+v", items[0])
	}
	if got := items[1]; got != (lockedCopyRow{Note: "a", Total: "10.00"}) {
		t.Errorf("the duplicated row = %+v, want only the Note and Total copied", got)
	}
}
