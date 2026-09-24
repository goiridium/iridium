package form_test

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	viewdefaults "github.com/iridiumgo/iridium/bootstrap/views/defaults"
	"github.com/iridiumgo/iridium/core/collections"
	"github.com/iridiumgo/iridium/core/context/ctxForm"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/form"
	"github.com/iridiumgo/iridium/network/wrapper"
)

type malformedModel struct {
	ID      uint
	Name    string
	Count   int
	Enabled bool
	Kind    string
	At      time.Time
	Notes   string
	Colour  string
	Level   int
	Tags    []string
	Ratio   float64
	Qty     int
}

// Drives a real edit form over HTTP with the common field types and
// submits malformed browser values to the refresh and action routes. Every
// response must be a 4xx (rejected transport or validation), never a panic or
// 5xx, and a rejected submission must not reach the driver.
func TestMalformedFormSubmissionsAreRejectedWithoutServerErrors(t *testing.T) {
	configureStatefulForms(t)
	batch.RegisterUserType[malformedModel]()
	viewdefaults.RegisterDefaultViews()

	at := time.Date(2026, 9, 24, 12, 0, 0, 0, time.Local)
	rows := []malformedModel{{ID: 1, Name: "original", Count: 7, Kind: "x", At: at, Colour: "#000000", Ratio: 2.5, Qty: 3}}
	definition := form.NewForm[malformedModel](slicedriver.NewSliceDriver(&rows, nil)).
		FEID("malformed").
		Operation("edit").
		Schema(
			components.NewInputResolvable[malformedModel, string]("Name"),
			components.NewInputResolvable[malformedModel, int]("Count"),
			components.NewSwitchResolvable[malformedModel, bool]("Enabled"),
			components.NewSelectResolvable[malformedModel, string]("Kind").
				Options([]collections.Pair[string, string]{{Key: "x", Value: "X"}, {Key: "y", Value: "Y"}}),
			components.NewTimeResolvable[malformedModel, time.Time]("At"),
			components.NewTextAreaResolvable[malformedModel, string]("Notes"),
			components.NewColorResolvable[malformedModel, string]("Colour"),
			components.NewRangeResolvable[malformedModel, int]("Level"),
			components.NewSelectResolvable[malformedModel, []string]("Tags").Multiple().
				Options([]collections.Pair[string, string]{{Key: "a", Value: "A"}}),
			components.NewInputResolvable[malformedModel, float64]("Ratio").Numeric().NumberBetween(0, 10),
			components.NewInputResolvable[malformedModel, int]("Qty").Integer().MinValue(0).MaxValue(99),
		)
	resolvable := form.NewFormResolvable("things/{id}", definition).
		Action(func(ctx *ctxForm.FormSubmit[malformedModel]) error {
			_, err := ctx.Save()
			return err
		})
	mux := http.NewServeMux()
	form.RegisterRoutes(resolvable, wrapper.NewGeneralMux(mux))

	initial := httptest.NewRequest(http.MethodGet, "/things/1/form", nil)
	initial.SetPathValue("id", "1")
	checkpoint, cookies := renderStatefulFormRequest(t, resolvable, initial)

	// What a browser submits for the untouched controls.
	browserDefaults := url.Values{
		"Name": {"original"}, "Count": {"7"}, "Enabled": {"false"}, "Kind": {"x"},
		"Notes": {""}, "Colour": {"#000000"}, "Level": {"0"}, "Tags": {""},
		"Ratio": {"2.5"}, "Qty": {"3"},
	}

	malformed := map[string]url.Values{
		"non-numeric int":        {"Count": {"abc"}},
		"overflowing int":        {"Count": {"99999999999999999999999"}},
		"switch garbage":         {"Enabled": {"maybe"}},
		"switch too many values": {"Enabled": {"true", "false", "x"}},
		"unknown option":         {"Kind": {"zzz"}},
		"two single options":     {"Kind": {"x", "y"}},
		"unparseable time":       {"At": {"not-a-date"}},
		"impossible time":        {"At": {"2026-13-45T99:99"}},
		"bad colour":             {"Colour": {"#zzzzzz"}},
		"huge float range":       {"Level": {"-5e99"}},
		"NaN range":              {"Level": {"NaN"}},
		"forged array index":     {"Tags[0]": {"a"}, "Tags[99999999]": {"a"}},
		"NaN float in range":     {"Ratio": {"NaN"}},
		"Inf float":              {"Ratio": {"+Inf"}},
		"NaN bounded int":        {"Qty": {"NaN"}},
		"indexed scalar":         {"Name[0]": {"x"}},
		"undeclared deep path":   {"Unknown.Deep[3].Path": {"x"}},
	}
	for name, values := range malformed {
		for _, route := range []string{"/things/1/form/action", "/things/1/form"} {
			t.Run(name+" "+route, func(t *testing.T) {
				submitted := url.Values{}
				touched := make([]string, 0, len(values))
				for key, items := range browserDefaults {
					submitted[key] = items
				}
				for key, items := range values {
					submitted[key] = items
					touched = append(touched, key)
				}
				request := statefulFormRequest[malformedModel](t, http.MethodPost, route+"?feid=malformed", checkpoint, cookies, "", submitted, touched, nil)
				request.Header.Set("HX-Request", "true")
				request.Header.Set("HX-Current-URL", "/things/1/edit")
				response := httptest.NewRecorder()
				func() {
					defer func() {
						if recovered := recover(); recovered != nil {
							t.Fatalf("panicked: %v", recovered)
						}
					}()
					mux.ServeHTTP(response, request)
				}()
				if response.Code >= 500 {
					t.Fatalf("status %d, body %q", response.Code, firstBodyLine(response.Body.String()))
				}
			})
		}
	}

	if got := rows[0]; got.Name != "original" || got.Count != 7 || got.Kind != "x" || !got.At.Equal(at) || got.Ratio != 2.5 || got.Qty != 3 {
		t.Fatalf("a malformed submission reached the driver: %+v", got)
	}
}

func firstBodyLine(body string) string {
	if index := strings.IndexByte(body, '\n'); index >= 0 {
		body = body[:index]
	}
	if len(body) > 160 {
		body = body[:160]
	}
	return body
}
