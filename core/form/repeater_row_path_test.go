package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/logger"
	"github.com/goiridium/iridium/core/ref"
	"github.com/goiridium/iridium/network/wrapper"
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
	previousAsserts := logger.Asserts()
	logger.SetAsserts(true)
	t.Cleanup(func() { logger.SetAsserts(previousAsserts) })
	batch.RegisterUserType[rowPathModel]()
	viewdefaults.RegisterDefaultViews()

	var getErr, setErr error
	var firstRow string
	rows := []rowPathModel{{ID: 1, Title: "t", Lines: []rowPathLine{{Text: "only"}}}}
	definition := form.New[rowPathModel](nil).
		ID("row-path").
		Operation("edit").
		FillModel(func(*ctxform.FormSubmit[rowPathModel]) (*rowPathModel, error) {
			copied := rows[0]
			return &copied, nil
		}).
		Schema(
			fields.NewInput[rowPathModel]("Title").
				Live().
				AfterStateUpdated(func(state string, ctx *ctxform.Field[rowPathModel]) (string, error) {
					firstRow, _ = ctx.Get(ref.Path[string]("Lines/[0]/Text"))
					_, getErr = ctx.Get(ref.Path[string]("Lines/[2]/Text"))
					setErr = ctx.Set(ref.Path[string]("Lines/[2]/Text"), "x")
					return state, nil
				}),
			repeater.NewRepeater[rowPathModel]("Lines").
				Schema(fields.NewInput[rowPathModel]("Text")),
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
