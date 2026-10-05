package form_test

import (
	"net/http"
	"net/url"
	"testing"

	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/field"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/components/config"
)

// Input.URL() only set the input's type: the browser's url check accepts
// javascript: URLs, and the server checked nothing, so a crafted post stored
// one for the app to render as a link or redirect to. The input now carries
// rules.URL (http and https), whichever way its type was set to url.
func TestURLInputRefusesScriptURLs(t *testing.T) {
	input := func() *components.InputResolvable[lengthLimitedModel, string] {
		return components.NewInputResolvable[lengthLimitedModel, string]("Code")
	}
	for name, schema := range map[string]field.IFormFieldResolvable[lengthLimitedModel]{
		"URL()":        input().URL(),
		"Type(url)":    input().Type(config.URLInputType),
		"TypeFn (url)": input().TypeFn(func(*ctxForm.Field[lengthLimitedModel]) config.InputType { return config.URLInputType }),
	} {
		t.Run(name, func(t *testing.T) {
			response, rows := saveLengthLimited(t, []field.IFormFieldResolvable[lengthLimitedModel]{schema},
				lengthLimitedModel{Code: "https://kept.example"}, url.Values{"Code": {"javascript:alert(1)"}}, []string{"Code"})
			if response.Code != http.StatusUnprocessableEntity || rows[0].Code != "https://kept.example" {
				t.Fatalf("saving a javascript: URL: status %d, stored %q; want 422 and the stored URL kept", response.Code, rows[0].Code)
			}

			response, rows = saveLengthLimited(t, []field.IFormFieldResolvable[lengthLimitedModel]{schema},
				lengthLimitedModel{Code: "https://kept.example"}, url.Values{"Code": {"https://new.example/page"}}, []string{"Code"})
			if response.Code != http.StatusOK || rows[0].Code != "https://new.example/page" {
				t.Fatalf("saving an https URL: status %d, stored %q; want it saved", response.Code, rows[0].Code)
			}
		})
	}
}
