package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync/atomic"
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
)

type rvHiddenRow struct {
	ID   uint
	Code string
}

type rvHiddenRowsModel struct {
	ID    uint
	Name  string
	Items []rvHiddenRow
}

func rvMergeCookies(cookies []*http.Cookie, recorder *httptest.ResponseRecorder) []*http.Cookie {
	kept := map[string]*http.Cookie{}
	for _, cookie := range cookies {
		kept[cookie.Name] = cookie
	}
	for _, cookie := range (&http.Response{Header: recorder.Header()}).Cookies() {
		kept[cookie.Name] = cookie
	}
	out := make([]*http.Cookie, 0, len(kept))
	for _, cookie := range kept {
		out = append(out, cookie)
	}
	return out
}

// Reviewer probe for e577d856: a repeater row field refused while visible
// keeps its value in the draft; once the field is hidden its rules no longer
// run, and repeater rows are rebuilt from the draft on save.
func TestReviewerHiddenRowFieldSavesItsUnvalidatedDraft(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[rvHiddenRowsModel]()
	viewdefaults.RegisterDefaultViews()
	var hide atomic.Bool
	rows := []rvHiddenRowsModel{{ID: 1, Name: "n", Items: []rvHiddenRow{{ID: 11, Code: "ok"}}}}
	definition := form.NewForm[rvHiddenRowsModel](slicedriver.NewSliceDriver(&rows, nil)).
		FEID("hidden-row").
		Operation("edit").
		RerenderAfterSubmit().
		Schema(
			components.NewInputResolvable[rvHiddenRowsModel, string]("Name"),
			repeater.NewRepeaterResolvable[rvHiddenRowsModel]("Items").
				Schema(
					components.NewInputResolvable[rvHiddenRowsModel, string]("Code").
						MaxLength(3).
						HiddenFn(func(*ctxForm.Field[rvHiddenRowsModel]) bool { return hide.Load() }),
				),
		)
	resolvable := form.NewFormResolvable("hidden-row/{id}", definition)

	initial := httptest.NewRequest(http.MethodGet, "/hidden-row/1/form", nil)
	initial.SetPathValue("id", "1")
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)

	submit := func(from *form.FormConcrete, values url.Values, touched []string) (*form.FormConcrete, error, int) {
		request := statefulFormRequest[rvHiddenRowsModel](t, http.MethodPost, "/hidden-row/1/form/action?feid=hidden-row", from, cookies, "", values, touched, nil)
		request.SetPathValue("id", "1")
		request.Header.Set("HX-Request", "true")
		request.Header.Set("HX-Current-URL", "/hidden-row/1/edit")
		recorder := httptest.NewRecorder()
		concrete, err := bootstrap.ResolveConcreteWithRequest[*form.FormResolvable[rvHiddenRowsModel], *form.FormConcrete, *ctxForm.FormSubmit[rvHiddenRowsModel]](
			recorder, request, resolvers.FormResolverAction, resolvable,
		)
		cookies = rvMergeCookies(cookies, recorder)
		return concrete, err, recorder.Code
	}

	refused, err, code := submit(checkpoint, url.Values{"Name": {"n"}, "Items[0].Code": {"TOOLONG"}}, []string{"Items[0].Code"})
	t.Logf("Code visible, TOOLONG submitted: err %v, status %d, stored %+v", err, code, rows[0].Items)
	if refused == nil || refused.StateTokenStr == "" {
		t.Fatalf("no refused form to continue from (err %v)", err)
	}

	// The browser still shows Code; a live change of Name re-renders the form
	// with Code hidden (as a HiddenFn reading another field would).
	hide.Store(true)
	liveRequest := statefulFormRequest[rvHiddenRowsModel](t, http.MethodPost, "/hidden-row/1/form/live?feid=hidden-row", refused, cookies, "",
		url.Values{"Name": {"n2"}, "Items[0].Code": {"TOOLONG"}}, []string{"Name"}, nil)
	liveRequest.SetPathValue("id", "1")
	liveRequest.Header.Set("HX-Request", "true")
	liveRequest.Header.Set("X-Iridium-Field", "Name")
	liveRecorder := httptest.NewRecorder()
	live, liveErr := bootstrap.ResolveConcreteWithRequest[*form.FormResolvable[rvHiddenRowsModel], *form.FormConcrete, *ctxForm.FormSubmit[rvHiddenRowsModel]](
		liveRecorder, liveRequest, resolvers.FormResolverLive, resolvable,
	)
	cookies = rvMergeCookies(cookies, liveRecorder)
	t.Logf("live (Code now hidden): err %v, status %d", liveErr, liveRecorder.Code)
	if live == nil || live.StateTokenStr == "" {
		t.Fatalf("no live form to continue from (err %v)", liveErr)
	}
	_, err, code = submit(live, url.Values{"Name": {"n2"}}, []string{"Name"})
	t.Logf("Code hidden, Name changed: err %v, status %d, stored %+v", err, code, rows[0])
	if len(rows[0].Items) > 0 && rows[0].Items[0].Code == "TOOLONG" {
		t.Errorf("the hidden field's refused draft value was saved without its rules: %+v", rows[0].Items)
	}
}
