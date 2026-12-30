package wrapper

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/goiridium/iridium/network/routes"
)

// A record page beneath another has a route that names {id} twice. net/http
// refused it with "duplicate wildcard name", which names neither the page nor
// what to change; a page whose slug is "" was refused as an "invalid pattern".
// Each says what to do.
func TestAPatternNetHTTPRefusesSaysWhatToChange(t *testing.T) {
	for pattern, want := range map[string][]string{
		"GET /orders/{id}/edit/lines/{id}/edit": {"/orders/{id}/edit/lines/{id}/edit", "{id} twice", "RecordParam"},
		"/{path}/files/{path...}":               {"{path} twice"},
		"":                                      {"empty slug", `"/"`},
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

// What runs on a table's row reads the row as "id" and an edited cell's column
// as "column", in middleware and in a callback's request. A page with an {id}
// in its own route keeps it.
func TestATablesRowReadsAsID(t *testing.T) {
	server := http.NewServeMux()
	mux := NewGeneralMux(server)
	var read string
	inline := "/table/inline/{" + routes.TableColumnParam + "}/{" + routes.TableRowParam + "}"
	for _, page := range []string{"/lines", "/orders/{id}"} {
		mux.HandleFunc("POST "+page+inline, func(_ http.ResponseWriter, r *http.Request) {
			read = r.PathValue("id") + " " + r.PathValue("column")
		})
	}
	for target, want := range map[string]string{
		"/lines/table/inline/Status/2":    "2 Status",
		"/orders/7/table/inline/Status/2": "7 Status",
	} {
		server.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodPost, target, nil))
		if read != want {
			t.Errorf("a callback on %s reads %q, want %q", target, read, want)
		}
	}
}

// A browser takes "." and ".." out of a path, so a value that is one goes into
// a URL as another segment. The route reads the value itself, and one that
// looks like what was written keeps apart from it. A catch-all reads the path.
func TestARouteReadsTheValueWrittenAsASegment(t *testing.T) {
	server := http.NewServeMux()
	mux := NewGeneralMux(server)
	var read string
	for pattern, name := range map[string]string{"/tags/{id}/edit": "id", "/files/{path...}": "path"} {
		mux.HandleFunc(pattern, func(_ http.ResponseWriter, r *http.Request) { read = r.PathValue(name) })
	}
	written := map[string]string{}
	for _, value := range []string{".", "..", "~.", "~..", "~~.", "~", "~~", "...", "a.", ".a", "a/b", "50%", "日本", "7"} {
		segment := routes.Segment(value)
		if segment == "." || segment == ".." || written[segment] != "" {
			t.Errorf("%q is written as %q, which a browser drops or %q has", value, segment, written[segment])
		}
		written[segment] = value
		read = ""
		server.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/tags/"+segment+"/edit", nil))
		if read != value {
			t.Errorf("%q, written as %q, reads as %q", value, segment, read)
		}
	}
	server.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/files/notes/~.", nil))
	if read != "notes/~." {
		t.Errorf("a catch-all reads %q, want notes/~.", read)
	}
}
