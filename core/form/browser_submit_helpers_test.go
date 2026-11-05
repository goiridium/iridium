package form_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"

	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/core/formstate"
)

// These helpers drive a form over HTTP as a browser does: load it, then post
// back what its rendered controls hold, with the user's changes.

// browserValues are the values a browser submits for the form in body: each
// enabled named control's, and nothing for a display field, which renders
// none.
func browserValues(t *testing.T, body string) url.Values {
	t.Helper()
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	values := url.Values{}
	doc.Find("input[name], textarea[name], select[name]").Each(func(_ int, control *goquery.Selection) {
		if _, disabled := control.Attr("disabled"); disabled {
			return
		}
		name := control.AttrOr("name", "")
		switch goquery.NodeName(control) {
		case "textarea":
			values.Add(name, control.Text())
		case "select":
			control.Find("option[selected]").Each(func(_ int, option *goquery.Selection) {
				values.Add(name, option.AttrOr("value", option.Text()))
			})
		default:
			switch control.AttrOr("type", "text") {
			case "checkbox", "radio":
				if _, checked := control.Attr("checked"); checked {
					values.Add(name, control.AttrOr("value", "on"))
				}
			case "submit", "button", "file", "image", "reset":
			default:
				values.Add(name, control.AttrOr("value", ""))
			}
		}
	})
	if values.Get(form.StateFieldName) == "" {
		t.Fatalf("no form state token in the form to submit: %q", firstBodyLine(body))
	}
	return values
}

// browserSubmit posts the form in body, the HTML of the last response, as a
// browser does: every control's value, with changes made to the fields the
// user touched.
func browserSubmit(t *testing.T, mux http.Handler, path, page, body string, cookies []*http.Cookie, changes url.Values) *httptest.ResponseRecorder {
	t.Helper()
	values := browserValues(t, body)
	touched := make([]string, 0, len(changes))
	for name, items := range changes {
		values[name] = items
		touched = append(touched, name)
	}
	meta, err := json.Marshal(formstate.SubmissionMeta{Version: formstate.SubmissionMetaProtocolVersion, Touched: touched})
	if err != nil {
		t.Fatal(err)
	}
	values.Set(form.MetaFieldName, string(meta))
	field := ""
	if len(touched) == 1 {
		field = touched[0]
	}
	return postForm(mux, path, page, values, cookies, field)
}

// postForm posts values to path as htmx does from page, naming field as the
// one that changed when it is set.
func postForm(mux http.Handler, path, page string, values url.Values, cookies []*http.Cookie, field string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(http.MethodPost, path, bytes.NewBufferString(values.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("HX-Request", "true")
	request.Header.Set("HX-Current-URL", page)
	if field != "" {
		request.Header.Set("X-Iridium-Field", field)
	}
	for _, cookie := range cookies {
		request.AddCookie(cookie)
	}
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, request)
	return response
}

// fillForm loads the form at path, as the page holding it does.
func fillForm(t *testing.T, mux http.Handler, path string) (string, []*http.Cookie) {
	t.Helper()
	response := httptest.NewRecorder()
	mux.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
	if response.Code != http.StatusOK {
		t.Fatalf("GET %s: status %d, body %q", path, response.Code, firstBodyLine(response.Body.String()))
	}
	return response.Body.String(), (&http.Response{Header: response.Header()}).Cookies()
}
