package formworkflows_test

import (
	"bytes"
	"encoding/json"
	"maps"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/text/encoding/unicode"

	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/formstate"
)

// openForm is a form as a browser holds it: the values of its controls, and
// where it posts them.
type openForm struct {
	t   *testing.T
	mux http.Handler
	// action is the form's submit address. The other routes sit beside it.
	action  string
	page    string
	values  url.Values
	cookies []*http.Cookie
	// header is sent with every request, such as one that says who asks.
	header http.Header
}

// open loads path, a page or a modal's form, and takes the form in it.
func open(t *testing.T, mux http.Handler, path string, header ...http.Header) *openForm {
	t.Helper()
	f := &openForm{t: t, mux: mux, page: path}
	if len(header) > 0 {
		f.header = header[0]
	}
	response := f.send(httptest.NewRequest(http.MethodGet, path, nil))
	if response.Code != http.StatusOK {
		t.Fatalf("GET %s: status %d", path, response.Code)
	}
	f.cookies = response.Result().Cookies()
	f.take(response)
	return f
}

// take reads the form in response, which replaces the one in the page.
func (f *openForm) take(response *httptest.ResponseRecorder) {
	f.t.Helper()
	// A browser reads a NUL and bytes that aren't UTF-8 as U+FFFD.
	page, err := unicode.UTF8.NewDecoder().String(response.Body.String())
	if err != nil {
		f.t.Fatal(err)
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(strings.ReplaceAll(page, "\x00", "\uFFFD")))
	if err != nil {
		f.t.Fatal(err)
	}
	rendered := doc.Find(`form[hx-post*="/form/action"]`).First()
	if rendered.Length() == 0 {
		f.t.Fatalf("no form in the response: status %d", response.Code)
	}
	f.action = rendered.AttrOr("hx-post", "")
	f.values = url.Values{}
	rendered.Find("input[name], textarea[name], select[name]").Each(func(_ int, control *goquery.Selection) {
		// A template's content, such as a select's list with its search box,
		// is shown outside the form.
		if _, disabled := control.Attr("disabled"); disabled || control.Closest("template").Length() > 0 {
			return
		}
		name := control.AttrOr("name", "")
		switch goquery.NodeName(control) {
		case "textarea":
			f.values.Add(name, control.Text())
		case "select":
			control.Find("option[selected]").Each(func(_ int, option *goquery.Selection) {
				f.values.Add(name, option.AttrOr("value", option.Text()))
			})
		default:
			switch control.AttrOr("type", "text") {
			case "checkbox", "radio":
				if _, checked := control.Attr("checked"); checked {
					f.values.Add(name, control.AttrOr("value", "on"))
				}
			case "submit", "button", "file", "image", "reset":
			default:
				f.values.Add(name, control.AttrOr("value", ""))
			}
		}
	})
}

func (f *openForm) send(request *http.Request) *httptest.ResponseRecorder {
	for name, values := range f.header {
		request.Header[name] = values
	}
	for _, cookie := range f.cookies {
		request.AddCookie(cookie)
	}
	response := httptest.NewRecorder()
	f.mux.ServeHTTP(response, request)
	return response
}

// route is the address of one of the form's routes: "/form/live".
func (f *openForm) route(name string) string {
	return strings.Replace(f.action, "/form/action", name, 1)
}

// post sends the form's controls to one of its routes as htmx does, with the
// controls the user changed and the repeater commands they gave.
func (f *openForm) post(route string, changes url.Values, commands ...formstate.StructuralCommand) *httptest.ResponseRecorder {
	f.t.Helper()
	values := url.Values{}
	for name, items := range f.values {
		values[name] = items
	}
	meta := formstate.SubmissionMeta{Version: formstate.SubmissionMetaProtocolVersion, Commands: commands}
	trigger := ""
	for _, name := range slices.Sorted(maps.Keys(changes)) {
		values[name] = changes[name]
		meta.Touched = append(meta.Touched, name)
		trigger = name
	}
	if len(commands) > 0 {
		trigger = commands[0].Path
	}
	encoded, err := json.Marshal(meta)
	if err != nil {
		f.t.Fatal(err)
	}
	values.Set(form.MetaFieldName, string(encoded))
	request := httptest.NewRequest(http.MethodPost, f.route(route), strings.NewReader(values.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("HX-Request", "true")
	request.Header.Set("HX-Current-URL", f.page)
	if route == "/form/live" {
		request.Header.Set("X-Iridium-Field", trigger)
	}
	return f.send(request)
}

// live sends the change a user made to one live field.
func (f *openForm) live(field string, values ...string) *httptest.ResponseRecorder {
	f.t.Helper()
	return f.post("/form/live", url.Values{field: values})
}

// save submits the form with the changes the user made.
func (f *openForm) save(changes url.Values) *httptest.ResponseRecorder {
	f.t.Helper()
	return f.post("/form/action", changes)
}

// search asks for a remote select's options.
func (f *openForm) search(field, query string) *httptest.ResponseRecorder {
	f.t.Helper()
	body := url.Values{"q": {query}, form.StateFieldName: f.values[form.StateFieldName]}
	target, _, _ := strings.Cut(f.route("/form/search"), "?")
	request := httptest.NewRequest(http.MethodPost, target+"?field="+url.QueryEscape(field), strings.NewReader(body.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.Header.Set("HX-Request", "true")
	return f.send(request)
}

// upload sends a file to an upload field.
func (f *openForm) upload(field, filename string) *httptest.ResponseRecorder {
	f.t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	_ = writer.WriteField(form.StateFieldName, f.values.Get(form.StateFieldName))
	part, err := writer.CreateFormFile(field, filename)
	if err != nil {
		f.t.Fatal(err)
	}
	_, _ = part.Write([]byte("a file's content"))
	_ = writer.Close()
	target, _, _ := strings.Cut(f.route("/form/upload"), "?")
	request := httptest.NewRequest(http.MethodPost, target, &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	request.Header.Set("Upload-File-Name", field)
	return f.send(request)
}

// remove takes a file out of an upload field.
func (f *openForm) remove(field, id string) *httptest.ResponseRecorder {
	f.t.Helper()
	target, _, _ := strings.Cut(f.route("/form/upload"), "?")
	request := httptest.NewRequest(http.MethodPost, target+"?id="+url.QueryEscape(id)+"&_method=DELETE", nil)
	request.Header.Set("Upload-File-Name", field)
	request.Header.Set("X-Iridium-State", f.values.Get(form.StateFieldName))
	return f.send(request)
}
