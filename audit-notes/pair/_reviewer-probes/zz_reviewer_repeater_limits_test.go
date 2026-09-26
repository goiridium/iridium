package form_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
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

type rvLimitLine struct {
	Note string
}

type rvLimitModel struct {
	ID    uint
	Lines []rvLimitLine
}

// Reviewer probe: at MinCount the card still renders its delete button and at
// MaxCount its duplicate button. What does the server answer when the user
// clicks them?
func TestReviewerRepeaterButtonsAtTheLimits(t *testing.T) {
	for name, command := range map[string]formstate.StructuralCommandType{
		"remove at MinCount":    formstate.StructuralCommandRemove,
		"duplicate at MaxCount": formstate.StructuralCommandDuplicate,
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[rvLimitModel]()
			viewdefaults.RegisterDefaultViews()
			rows := []rvLimitModel{{ID: 1, Lines: []rvLimitLine{{Note: "only"}}}}
			definition := form.NewForm[rvLimitModel](slicedriver.NewSliceDriver(&rows, nil)).
				FEID("limits").
				Operation("edit").
				Schema(repeater.NewRepeaterResolvable[rvLimitModel]("Lines").
					MinCount(1).MaxCount(1).Deletable().Duplicable().
					Schema(components.NewInputResolvable[rvLimitModel, string]("Note")))
			resolvable := form.NewFormResolvable("limits/{id}", definition)
			mux := http.NewServeMux()
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))
			initial := httptest.NewRequest(http.MethodGet, "/limits/1/form", nil)
			initial.SetPathValue("id", "1")
			checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)

			var itemID string
			for _, f := range checkpoint.FieldsArr {
				rep, ok := f.(*repeater.RepeaterConcrete)
				if !ok {
					continue
				}
				ids := rep.RepeaterStateItemIDs()
				if len(ids) == 1 {
					itemID = ids[0]
				}
				var html bytes.Buffer
				if err := rep.Component().Render(context.Background(), &html); err != nil {
					t.Fatal(err)
				}
				t.Logf("rendered: remove button %t, duplicate button %t, add button %t",
					strings.Contains(html.String(), "data-repeater-remove"),
					strings.Contains(html.String(), "data-repeater-duplicate"),
					strings.Contains(html.String(), "ir-repeater-add-button"))
			}
			if itemID == "" {
				t.Fatal("no repeater item ID")
			}
			meta, err := json.Marshal(formstate.SubmissionMeta{
				Version:  formstate.SubmissionMetaProtocolVersion,
				Commands: []formstate.StructuralCommand{{Type: command, Path: "Lines", ItemID: itemID}},
			})
			if err != nil {
				t.Fatal(err)
			}
			request := statefulFormRequest[rvLimitModel](t, http.MethodPost, "/limits/1/form/live?feid=limits", checkpoint, cookies, "",
				nil, nil, url.Values{form.MetaFieldName: {string(meta)}})
			request.Header.Set("HX-Request", "true")
			request.Header.Set("X-Iridium-Field", "Lines")
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)
			t.Logf("status %d body %q", response.Code, firstBodyLine(response.Body.String()))
		})
	}
}
