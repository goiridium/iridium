package panel_test

import (
	"html"
	"net/http"
	"net/http/httptest"
	"net/url"
	"regexp"
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	"github.com/goiridium/iridium/bootstrap/views/defaults"
	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxForm"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/components"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/page/panel"
	formWidget "github.com/goiridium/iridium/core/widget/form"
	"github.com/goiridium/iridium/network/wrapper"
)

type remoteTagsItem struct {
	ID   uint
	Tags []string
}

type remoteTagsRecord struct {
	ID    uint
	Tags  []string
	Items []remoteTagsItem
}

var tagsSearchURL = regexp.MustCompile(`hx-post="([^"]*/form/search\?field=[^"]*Tags)"`)

var renderedFormState = regexp.MustCompile(`name="` + form.StateFieldName + `"[^>]*value="([^"]*)"`)

// SearchResultsUsing registers its search route on the select, and Multiple
// returns a copy with no routes of its own, which is the field the form
// registers: SearchResultsUsing(...).Multiple() rendered a search URL that
// answered 404, so the select never showed a result. Every order searches
// now, in a repeater's rows too.
func TestMultipleRemoteSearchSelectKeepsItsSearchRoute(t *testing.T) {
	defaults.RegisterDefaultViews()
	configureFormState(t)
	batch.RegisterUserType[remoteTagsRecord]()
	search := func(*ctxForm.SelectSearch) ([]collections.Pair[string, string], error) {
		return []collections.Pair[string, string]{{Key: "go", Value: "Golang"}}, nil
	}
	for name, schema := range map[string]func() field.IFormFieldResolvable[remoteTagsRecord]{
		"SearchResultsUsing then Multiple": func() field.IFormFieldResolvable[remoteTagsRecord] {
			return components.NewSelectResolvable[remoteTagsRecord, string]("Tags").Searchable().SearchResultsUsing(search).Multiple()
		},
		"Multiple then SearchResultsUsing": func() field.IFormFieldResolvable[remoteTagsRecord] {
			return components.NewSelectResolvable[remoteTagsRecord, string]("Tags").Searchable().Multiple().SearchResultsUsing(search)
		},
		"in a repeater's rows": func() field.IFormFieldResolvable[remoteTagsRecord] {
			return repeater.NewRepeaterResolvable[remoteTagsRecord]("Items").MinCount(1).Schema(
				components.NewSelectResolvable[remoteTagsRecord, string]("Tags").Searchable().SearchResultsUsing(search).Multiple())
		},
	} {
		t.Run(name, func(t *testing.T) {
			settings := formWidget.NewFormWidgetResolvable("settings", form.NewForm[remoteTagsRecord](nil).Schema(schema()))
			page := panel.NewCustomPanelPage("Reports", "/reports").HeaderWidgets(settings)
			page.CompileRoute("")
			mux := http.NewServeMux()
			page.RegisterRoutes(wrapper.NewGeneralMux(mux))

			rendered := httptest.NewRecorder()
			mux.ServeHTTP(rendered, httptest.NewRequest(http.MethodGet, "/reports", nil))
			match := tagsSearchURL.FindStringSubmatch(rendered.Body.String())
			if rendered.Code != http.StatusOK || match == nil {
				t.Fatalf("the page (status %d) rendered no search URL for the select", rendered.Code)
			}
			// The select searches through its form, sending the form's
			// checkpoint as the browser does.
			searchURL := html.UnescapeString(match[1])
			state := renderedFormState.FindStringSubmatch(rendered.Body.String())
			if state == nil {
				t.Fatal("the page rendered no form checkpoint")
			}
			body := url.Values{"q": {"go"}, form.StateFieldName: {html.UnescapeString(state[1])}}
			request := httptest.NewRequest(http.MethodPost, searchURL, strings.NewReader(body.Encode()))
			request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
			request.Header.Set("HX-Request", "true")
			for _, cookie := range rendered.Result().Cookies() {
				request.AddCookie(cookie)
			}
			response := httptest.NewRecorder()
			mux.ServeHTTP(response, request)
			if response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "Golang") {
				t.Fatalf("searching %s: status %d, body %.120q; want the search results", searchURL, response.Code, response.Body.String())
			}
		})
	}
}
