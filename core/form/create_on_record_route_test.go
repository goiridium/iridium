package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxbase"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/network/wrapper"
)

type routeComment struct {
	ID     uint
	PostID string
	Text   string
	Kind   string
}

// A row action on a post can add a comment: the form is for comments, and its
// route names the post. The form loaded the comment with the post's ID, even
// with the operation set to create, and saving wrote over that comment. A
// create form has no record on any route, and its callbacks read the route's
// value with Param.
func TestACreateFormIgnoresTheRecordItsRouteNames(t *testing.T) {
	type definition = *form.FormDefinitionResolvable[routeComment]
	fill := func(ctx *ctxform.FormSubmit[routeComment]) (*routeComment, error) {
		return &routeComment{PostID: ctx.Param("id")}, nil
	}
	for name, configure := range map[string]func(definition) definition{
		"Operation": func(d definition) definition { return d.Operation("create") },
		"OperationFn": func(d definition) definition {
			return d.OperationFn(func(*ctxbase.Context) (string, error) { return "create", nil })
		},
		"FillModel": func(d definition) definition { return d.Operation("create").FillModel(fill) },
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[routeComment]()
			viewdefaults.RegisterDefaultViews()

			existing := routeComment{ID: 7, PostID: "1", Text: "someone else's", Kind: "note"}
			rows := []routeComment{existing}
			var recordID, postID, savedPostID string
			resolvable := form.NewFormResolvable("posts/{id}", configure(form.New[routeComment](slicedriver.New(&rows, nil)).ID("add").Schema(
				fields.NewInput[routeComment]("Text").Required().Live(),
				fields.NewSelect[routeComment]("Kind").Options([]collections.Pair[string, string]{{Key: "note", Value: "Note"}, {Key: "question", Value: "Question"}}).Searchable(),
			).Action(func(ctx *ctxform.FormSubmit[routeComment]) error {
				recordID, postID = ctx.GetRecordID(), ctx.Param("id")
				_, err := ctx.Save()
				savedPostID = ctx.Param("id")
				return err
			})))
			mux := http.NewServeMux()
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))

			open := httptest.NewRequest(http.MethodGet, "/posts/7/form", nil)
			open.SetPathValue("id", "7")
			checkpoint, cookies := renderStatefulFormRequest(t, resolvable, open)
			for _, field := range checkpoint.FieldsArr {
				if got := strings.Join(field.GetValue(), ","); got != "" {
					t.Errorf("%s opens with %q, want it empty", field.GetFormName(), got)
				}
			}
			if want := "/posts/7/form/action"; checkpoint.ActionRouteStr != want {
				t.Errorf("the form posts to %q, want %q", checkpoint.ActionRouteStr, want)
			}

			for _, step := range []string{"live", "action"} {
				request := statefulFormRequest[routeComment](t, http.MethodPost, "/posts/7/form/"+step+"?feid=add", checkpoint, cookies, "",
					url.Values{"Text": {"a new comment"}}, []string{"Text"}, nil)
				request.Header.Set("HX-Request", "true")
				request.Header.Set("X-Iridium-Field", "Text")
				response := httptest.NewRecorder()
				mux.ServeHTTP(response, request)
				if response.Code != http.StatusOK {
					t.Fatalf("the %s request answered %d: %q", step, response.Code, firstBodyLine(response.Body.String()))
				}
			}
			if recordID != "" || postID != "7" {
				t.Errorf("the action read record %q and route value %q, want no record and 7", recordID, postID)
			}
			if savedPostID != "7" {
				t.Errorf("after the save the route value is %q, want 7", savedPostID)
			}
			if len(rows) != 2 || rows[0] != existing || rows[1].ID == 7 || rows[1].Text != "a new comment" {
				t.Fatalf("the save left %+v, want comment 7 as it was and one new comment", rows)
			}
		})
	}
}
