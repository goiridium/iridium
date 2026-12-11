package form_test

import (
	"bytes"
	"encoding/json"
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	viewdefaults "github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/formstate"
	"github.com/goiridium/iridium/core/notification"
	"github.com/goiridium/iridium/network/sse"
	"github.com/goiridium/iridium/network/wrapper"
)

type ticketModel struct {
	ID    uint
	Title string
}

var renderedStateToken = regexp.MustCompile(`name="` + form.StateFieldName + `"[^>]*value="([^"]*)"|value="([^"]*)"[^>]*name="` + form.StateFieldName + `"`)

// submitTicket posts the form in body (the HTML of the last response) with a
// new title, as the browser does after the form was swapped in.
func submitTicket(t *testing.T, mux http.Handler, route string, body string, cookies []*http.Cookie, title string) *httptest.ResponseRecorder {
	t.Helper()
	match := renderedStateToken.FindStringSubmatch(body)
	if match == nil {
		t.Fatalf("no form state token in the response to submit: %q", firstBodyLine(body))
	}
	meta, err := json.Marshal(formstate.SubmissionMeta{Version: formstate.SubmissionMetaProtocolVersion, Touched: []string{"Title"}})
	if err != nil {
		t.Fatal(err)
	}
	values := url.Values{
		form.StateFieldName: {html.UnescapeString(match[1] + match[2])},
		form.MetaFieldName:  {string(meta)},
		"Title":             {title},
	}
	request := httptest.NewRequest(http.MethodPost, route, bytes.NewBufferString(values.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("HX-Request", "true")
	request.Header.Set("X-Iridium-Field", "Title")
	for _, cookie := range cookies {
		request.AddCookie(cookie)
	}
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	return response
}

// queuedNotification drains the broker's queue, reporting whether a toast
// notification was among the messages.
// withBroker serves h's requests with broker, as an app's requests carry
// its own.
func withBroker(h http.Handler, broker *sse.Broker) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h.ServeHTTP(w, r.WithContext(sse.NewContext(r.Context(), broker)))
	})
}

func queuedNotification(broker *sse.Broker) bool {
	found := false
	for {
		select {
		case message := <-broker.Notifier:
			if strings.Contains(message.Content, `"type":"notify"`) {
				found = true
			}
		default:
			return found
		}
	}
}

// keepCookies updates cookies with those a response set, as a browser does.
func keepCookies(cookies []*http.Cookie, response *httptest.ResponseRecorder) []*http.Cookie {
	kept := map[string]*http.Cookie{}
	for _, cookie := range cookies {
		kept[cookie.Name] = cookie
	}
	for _, cookie := range (&http.Response{Header: response.Header()}).Cookies() {
		kept[cookie.Name] = cookie
	}
	result := make([]*http.Cookie, 0, len(kept))
	for _, cookie := range kept {
		result = append(result, cookie)
	}
	return result
}

// A create form on a route without a record parameter that stays on the page
// after saving (RerenderAfterSubmit, DisableReloadAfterSubmit) comes back as
// a fresh create draft, a "create another" form, after the save's success
// notification. It used to come back bound to the record just created while
// still posting to the create route, so its next request answered 400 "This
// form can no longer be continued".
func TestCreateFormThatStaysOnThePageStartsAFreshDraftAfterSaving(t *testing.T) {
	for name, stay := range map[string]func(*form.FormDefinitionResolvable[ticketModel]){
		"RerenderAfterSubmit":      func(d *form.FormDefinitionResolvable[ticketModel]) { d.RerenderAfterSubmit() },
		"DisableReloadAfterSubmit": func(d *form.FormDefinitionResolvable[ticketModel]) { d.DisableReloadAfterSubmit() },
	} {
		t.Run(name, func(t *testing.T) {
			configureStatefulForms(t)
			batch.RegisterUserType[ticketModel]()
			viewdefaults.RegisterDefaultViews()

			tickets := []ticketModel{}
			definition := form.New[ticketModel](slicedriver.New(&tickets, nil)).
				ID("ticket").
				SuccessNotification(notification.New("Ticket saved")).
				Operation("create").
				Schema(fields.NewInput[ticketModel]("Title")).
				Action(func(ctx *ctxform.FormSubmit[ticketModel]) error {
					_, err := ctx.Save()
					return err
				})
			stay(definition)
			resolvable := form.NewFormResolvable("tickets", definition)
			mux := http.NewServeMux()
			form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))

			fill := httptest.NewRecorder()
			mux.ServeHTTP(fill, httptest.NewRequest(http.MethodGet, "/tickets/form", nil))
			cookies := (&http.Response{Header: fill.Header()}).Cookies()
			broker := sse.NewBroker()
			app := withBroker(mux, broker)

			first := submitTicket(t, app, "/tickets/form/action?feid=ticket", fill.Body.String(), cookies, "Printer jammed")
			if first.Code != http.StatusOK || len(tickets) != 1 {
				t.Fatalf("first save: status %d, %d ticket(s); body %q", first.Code, len(tickets), firstBodyLine(first.Body.String()))
			}
			if bytes.Contains(first.Body.Bytes(), []byte("Printer jammed")) {
				t.Error("the form after saving still holds the saved values; want a fresh create draft")
			}
			if !queuedNotification(broker) {
				t.Error("no success notification was sent for the save")
			}
			cookies = keepCookies(cookies, first)

			live := submitTicket(t, app, "/tickets/form/live?feid=ticket", first.Body.String(), cookies, "Scanner")
			if live.Code != http.StatusOK {
				t.Fatalf("live update on the form shown after saving: status %d, body %q", live.Code, firstBodyLine(live.Body.String()))
			}

			second := submitTicket(t, app, "/tickets/form/action?feid=ticket", first.Body.String(), cookies, "Monitor flickers")
			if second.Code != http.StatusOK {
				t.Fatalf("second save on the form shown after saving: status %d, body %q", second.Code, firstBodyLine(second.Body.String()))
			}
			if len(tickets) != 2 || tickets[0].Title != "Printer jammed" || tickets[1].Title != "Monitor flickers" {
				t.Fatalf("want two tickets created, got %+v", tickets)
			}
		})
	}
}
