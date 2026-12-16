package wrapper

import (
	"fmt"
	"net/http"
	"strings"
	"testing"
)

// A table on a page at {id}/edit has routes that name {id} twice, the page's
// record and the table's row. net/http refused them with "duplicate wildcard
// name", which names neither the page nor what to change; a page whose slug is
// "" was refused as an "invalid pattern". Each says what to do.
func TestAPatternNetHTTPRefusesSaysWhatToChange(t *testing.T) {
	for pattern, want := range map[string][]string{
		"POST /{id}/orders/table/inline/{column}/{id}": {"/{id}/orders/table/inline/{column}/{id}", "{id} twice", "RecordParam"},
		"/{path}/files/{path...}":                      {"{path} twice"},
		"":                                             {"empty slug", `"/"`},
	} {
		message := func() (message string) {
			defer func() { message = fmt.Sprint(recover()) }()
			NewGeneralMux(http.NewServeMux()).HandleFunc(pattern, func(http.ResponseWriter, *http.Request) {})
			return ""
		}()
		for _, part := range want {
			if !strings.Contains(message, part) {
				t.Errorf("registering %q panicked with %q, want it to say %s", pattern, message, part)
			}
		}
	}

	for _, pattern := range []string{"GET /{order}/rows/{id}", "/files/{path...}", "/{$}", "example.com/{id}/x"} {
		NewGeneralMux(http.NewServeMux()).HandleFunc(pattern, func(http.ResponseWriter, *http.Request) {})
	}
}
