package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/config"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/layout/repeater"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type rowPathLine struct {
	Text string
}

type rowPathModel struct {
	ID    uint
	Title string
	Lines []rowPathLine
}

// A path through a repeater row ("Lines/[2]/Text") resolves only while that
// row exists, so whether it resolves depends on the data. Get and Set on
// such a path used to assert (a panic whenever internal asserts are on, the
// default outside production). They now return the error.
func TestGetAndSetOnAMissingRepeaterRowReturnAnError(t *testing.T) {
	configureStatefulForms(t)
	config.Config.EnableInternalAsserts = true
	batch.RegisterUserType[rowPathModel]()
	viewdefaults.RegisterDefaultViews()

	var getErr, setErr error
	var firstRow string
	rows := []rowPathModel{{ID: 1, Title: "t", Lines: []rowPathLine{{Text: "only"}}}}
	definition := form.NewForm[rowPathModel](nil).
		FEID("row-path").
		Operation("edit").
		FillModel(func(*ctxForm.FormSubmit[rowPathModel]) (*rowPathModel, error) {
			copied := rows[0]
			return &copied, nil
		}).
		Schema(
			components.NewInputResolvable[rowPathModel, string]("Title").
				Live().
				AfterStateUpdated(func(state string, ctx *ctxForm.Field[rowPathModel]) (string, error) {
					firstRow, _ = ctx.Get("Lines/[0]/Text")
					_, getErr = ctx.Get("Lines/[2]/Text")
					setErr = ctx.Set("Lines/[2]/Text", "x")
					return state, nil
				}),
			repeater.NewRepeaterResolvable[rowPathModel]("Lines").
				Schema(components.NewInputResolvable[rowPathModel, string]("Text")),
		)
	resolvable := form.NewFormResolvable("row-path", definition)
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))

	checkpoint, cookies := renderStatefulForm(t, resolvable, "/row-path/form")
	request := statefulFormRequest[rowPathModel](t, http.MethodPost, "/row-path/form/live?feid=row-path", checkpoint, cookies, "",
		url.Values{"Title": {"changed"}, "Lines[0].Text": {"only"}}, []string{"Title"}, nil)
	request.Header.Set("HX-Request", "true")
	request.Header.Set("X-Iridium-Field", "Title")
	response := httptest.NewRecorder()
	func() {
		defer func() {
			if recovered := recover(); recovered != nil {
				t.Fatalf("live request panicked: %v", recovered)
			}
		}()
		mux.ServeHTTP(response, request)
	}()
	if response.Code != http.StatusOK {
		t.Fatalf("live request: status %d, body %q", response.Code, firstBodyLine(response.Body.String()))
	}
	if firstRow != "only" {
		t.Fatalf("an existing row did not resolve: got %q", firstRow)
	}
	if getErr == nil || setErr == nil {
		t.Fatalf("expected errors for the missing row, got Get %v and Set %v", getErr, setErr)
	}
}
