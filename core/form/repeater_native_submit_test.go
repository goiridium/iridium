package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/layout/repeater"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
)

// Each repeater rendered a hidden input named after itself, its live
// trigger. form_state.js leaves it out of every request, but a client that
// submits the form's named controls as rendered (no JavaScript) sent it, and
// the server refused the undeclared control with a 400 ("This form can no
// longer be continued"). The input has no name, so every control a form
// renders with a name is one it declares.
func TestARepeaterFormSubmittedAsRenderedIsAccepted(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[repCmdModel]()
	viewdefaults.RegisterDefaultViews()
	rows := []repCmdModel{{ID: 1, Comments: []repCmdItem{{"a"}, {"b"}}}}
	definition := form.NewForm[repCmdModel](slicedriver.NewSliceDriver(&rows, nil)).FEID("rp").Operation("edit").Schema(
		repeater.NewRepeaterResolvable[repCmdModel]("Comments").Deletable().
			Schema(components.NewInputResolvable[repCmdModel, string]("Comment")),
	)
	resolvable := form.NewFormResolvable("rp/{id}", definition).Action(func(ctx *ctxForm.FormSubmit[repCmdModel]) error {
		_, err := ctx.Save()
		return err
	})
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))

	page := httptest.NewRecorder()
	mux.ServeHTTP(page, httptest.NewRequest(http.MethodGet, "/rp/1/form", nil))
	if page.Code != http.StatusOK {
		t.Fatalf("render: status %d", page.Code)
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(page.Body.String()))
	if err != nil {
		t.Fatal(err)
	}
	// What a browser submits: every enabled, named control with its value.
	values := url.Values{}
	doc.Find("form input[name], form textarea[name], form select[name]").Each(func(_ int, control *goquery.Selection) {
		if _, disabled := control.Attr("disabled"); disabled {
			return
		}
		switch control.AttrOr("type", "") {
		case "button", "submit", "reset", "file":
			return
		}
		name := control.AttrOr("name", "")
		if name == "Comments[1].Comment" {
			values.Add(name, "edited")
			return
		}
		values.Add(name, control.AttrOr("value", ""))
	})
	action := doc.Find("form").AttrOr("hx-post", "")
	submit := httptest.NewRequest(http.MethodPost, action, strings.NewReader(values.Encode()))
	submit.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	submit.Header.Set("HX-Request", "true")
	submit.Header.Set("HX-Current-URL", "/rp/1/edit")
	for _, cookie := range page.Result().Cookies() {
		submit.AddCookie(cookie)
	}
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, submit)
	if response.Code != http.StatusOK {
		t.Fatalf("submitting %v to %s: status %d, body %q", values, action, response.Code, firstBodyLine(response.Body.String()))
	}
	if got := rows[0].Comments; len(got) != 2 || got[1].Comment != "edited" {
		t.Fatalf("saved %+v, want the edited second comment", got)
	}
}
