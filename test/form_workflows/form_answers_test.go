package formworkflows_test

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/PuerkitoBio/goquery"

	"github.com/goiridium/iridium/core/collections"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxrules"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/field/layout/tabs"
	"github.com/goiridium/iridium/core/files"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/formstate"
	"github.com/goiridium/iridium/core/iridium"
	"github.com/goiridium/iridium/core/page/pages"
	"github.com/goiridium/iridium/core/panel"
	"github.com/goiridium/iridium/core/resource"
	"github.com/goiridium/iridium/core/rules"
	"github.com/goiridium/iridium/internal/apptest"
)

// A trip's fields depend on one another, on the record and on what the form's
// hooks do.
type trip struct {
	ID      uint
	Name    string
	Kind    string
	Country string
	City    string
	Reason  string
	Budget  string
	When    time.Time
	Stops   []tripStop
}

type tripStop struct{ Place, Night string }

type (
	tripField = *ctxform.Field[trip]
	tripForm  = *ctxform.FormSubmit[trip]
	tripPair  = collections.Pair[string, string]
)

// answers is a form in use: it writes down what each request answers.
type answers struct {
	*openForm
	rows *[]trip
	// items are the identities of the repeater's rows, in the order shown.
	items []string
	log   strings.Builder
}

func (a *answers) item(index int) string {
	if index < len(a.items) {
		return a.items[index]
	}
	return "missing"
}

// use opens the page of a form over one stored trip, for a new record when
// operation is create.
func use(t *testing.T, operation string, define func(def *form.FormDefinitionResolvable[trip])) *answers {
	t.Helper()
	configureStatefulForms(t)
	rows := &[]trip{{ID: 1, Name: "Visit", Kind: "work", Country: "ca", City: "tor", Reason: "a client", Budget: "100", When: time.Date(2026, 12, 24, 0, 0, 0, 0, time.UTC), Stops: []tripStop{{Place: "Ottawa", Night: "1"}}}}
	def := form.New[trip](slicedriver.New(rows, nil)).ID("trip").RerenderAfterSubmit()
	define(def)
	mux := http.NewServeMux()
	app, err := iridium.NewApp(apptest.Config())
	if err != nil {
		t.Fatal(err)
	}
	page, path := pages.NewPanelFormRecordPage[trip](operation, "{id}/"+operation, def).Operation(operation), "/trips/trips/1/"+operation
	items := resource.New[trip]("Trips")
	if operation == "create" {
		path = "/trips/trips/create"
		items = items.Pages(pages.NewPanelFormPage[trip]("create", "create", def).Operation("create"))
	} else {
		items = items.Pages(page)
	}
	app.RegisterPanels(panel.New(mux).ID("trips").Path("trips").PanelItems(items)).Initialize(mux)
	a := &answers{openForm: open(t, mux, path), rows: rows}
	a.page = path
	response := a.send(httptest.NewRequest(http.MethodGet, path, nil))
	a.note("open", response)
	return a
}

// note writes down what the response shows of the form, which replaces the
// one in the page: each control's value, label, choices and messages.
func (a *answers) note(request string, response *httptest.ResponseRecorder) {
	a.t.Helper()
	fmt.Fprintf(&a.log, "%s: %d", request, response.Code)
	for _, header := range []string{"HX-Refresh", "HX-Redirect", "HX-Location", "HX-Reswap"} {
		if value := response.Header().Get(header); value != "" {
			fmt.Fprintf(&a.log, " %s %s", header, value)
		}
	}
	a.log.WriteString("\n")
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(response.Body.String()))
	if err != nil {
		a.t.Fatal(err)
	}
	if doc.Find(`form[hx-post*="/form/action"]`).Length() == 0 {
		return
	}
	a.take(response)
	body := response.Body.String()
	if a.items = nil; strings.Contains(body, "data-repeater-item-id") {
		doc.Find("[data-repeater-item-id]").Each(func(_ int, row *goquery.Selection) {
			a.items = append(a.items, row.AttrOr("data-repeater-item-id", ""))
		})
		fmt.Fprintf(&a.log, "  %d rows, add %v, remove %v, copy %v\n", len(a.items), strings.Contains(body, "addItem"),
			strings.Contains(body, "removeItem("), strings.Contains(body, "duplicateItem("))
	}
	doc.Find("input[name], textarea[name], select[name]").Each(func(_ int, control *goquery.Selection) {
		name, id := control.AttrOr("name", ""), control.AttrOr("id", "")
		if name == form.StateFieldName || name == form.MetaFieldName || id == "" || control.Closest("template").Length() > 0 {
			return
		}
		fmt.Fprintf(&a.log, "  %s", name)
		if label := strings.TrimSpace(doc.Find(`label[for="` + id + `"]`).Text()); label != name {
			fmt.Fprintf(&a.log, " (%s)", strings.Join(strings.Fields(label), " "))
		}
		if goquery.NodeName(control) == "select" {
			var offered []string
			control.Find("option").Each(func(_ int, option *goquery.Selection) {
				if value := option.AttrOr("value", ""); value != "" {
					offered = append(offered, value)
				}
			})
			fmt.Fprintf(&a.log, " = %s of %s", control.Find("option[selected]").AttrOr("value", ""), strings.Join(offered, "|"))
		} else {
			a.log.WriteString(" =")
			if value := control.AttrOr("value", ""); value != "" {
				a.log.WriteString(" " + value)
			}
		}
		for _, state := range []string{"disabled", "readonly"} {
			if _, set := control.Attr(state); set {
				fmt.Fprintf(&a.log, ", %s", state)
			}
		}
		if message := strings.TrimSpace(doc.Find(`[id="` + id + `-error"]`).Text()); message != "" {
			fmt.Fprintf(&a.log, " ! %s", strings.Join(strings.Fields(message), " "))
		}
		a.log.WriteString("\n")
	})
	if submit := strings.TrimSpace(doc.Find(`form button[type="submit"]`).First().Text()); submit != "" && submit != "Save" && submit != "Submit" {
		fmt.Fprintf(&a.log, "  [%s]\n", strings.Join(strings.Fields(submit), " "))
	}
}

func (a *answers) stored() {
	for _, row := range *a.rows {
		fmt.Fprintf(&a.log, "stored: %d %s, %s, %s %s, %s, %s", row.ID, row.Name, row.Kind, row.Country, row.City, row.Reason, row.Budget)
		for _, stop := range row.Stops {
			fmt.Fprintf(&a.log, ", %s %s", stop.Place, stop.Night)
		}
		a.log.WriteString("\n")
	}
}

func (a *answers) want(want string) {
	a.t.Helper()
	if got := strings.TrimSpace(a.log.String()); got != strings.TrimSpace(want) {
		a.t.Errorf("the form answered:\n%s\n\nwant:\n%s", got, strings.TrimSpace(want))
	}
}

func change(pairs ...string) url.Values {
	values := url.Values{}
	for index := 0; index+1 < len(pairs); index += 2 {
		values[pairs[index]] = []string{pairs[index+1]}
	}
	return values
}

// top leads to the form's own fields from a field in up to three layouts.
const top = "../../../"

// reads answers whether the field at path holds one of values.
func reads(path string, values ...string) func(ctx tripField) (bool, error) {
	return func(ctx tripField) (bool, error) {
		held, err := ctx.GetRaw(path)
		if err != nil && !errors.Is(err, ctxform.ErrNoField) {
			// The field has no value yet.
			return false, nil
		}
		return slices.Contains(values, held), err
	}
}

func kindSelect() *fields.SelectResolvable[trip] {
	return fields.NewSelect[trip]("Kind").Native().Live().Options([]tripPair{{Key: "work", Value: "Work"}, {Key: "leisure", Value: "Leisure"}})
}

// The fields of a response show what its request changed, whichever of them
// comes first in the form.
func TestFieldsReadWhatTheirRequestChanged(t *testing.T) {
	cities := map[string][]tripPair{"ca": {{Key: "tor", Value: "Toronto"}, {Key: "mtl", Value: "Montréal"}}, "fr": {{Key: "par", Value: "Paris"}}}
	a := use(t, "edit", func(def *form.FormDefinitionResolvable[trip]) {
		def.Schema(
			fields.NewInput[trip]("Reason").Required().VisibleFn(reads("Kind", "work")),
			fields.NewInput[trip]("Budget").DisabledFn(reads("Kind", "leisure")).LabelFn(func(ctx tripField) (string, error) {
				kind, err := ctx.Get("Kind")
				return "Budget for " + kind, err
			}),
			fields.NewSelect[trip]("City").Native().OptionsFn(func(ctx tripField) ([]tripPair, error) {
				country, err := ctx.Get("Country")
				return cities[country], err
			}),
			kindSelect(),
			fields.NewSelect[trip]("Country").Native().Live().Options([]tripPair{{Key: "ca", Value: "Canada"}, {Key: "fr", Value: "France"}}),
		)
	})
	a.note("the kind hides one field and locks another", a.live("Kind", "leisure"))
	a.note("a locked field's change, tampered", a.post("/form", change("Budget", "999")))
	a.note("a hidden field's change, tampered", a.post("/form", change("Reason", "forged")))
	a.note("the kind back", a.live("Kind", "work"))
	a.note("a change, and the one that locks its field, at once", a.post("/form", change("Budget", "250", "Kind", "leisure")))
	a.note("the kind back again", a.live("Kind", "work"))
	a.note("saved with a change its own request locks", a.save(change("Budget", "300", "Kind", "leisure")))
	a.note("another country", a.live("Country", "fr"))
	a.note("saved with a city of the old one", a.save(nil))
	a.note("saved with a country and its city at once", a.save(change("Country", "ca", "City", "mtl")))
	a.stored()
	a.note("saved with a city that isn't offered, tampered", a.save(change("City", "par")))
	a.stored()
	a.want(`
open: 200
  Reason = a client
  Budget (Budget for work) = 100
  City = tor of tor|mtl
  Kind = work of work|leisure
  Country = ca of ca|fr
the kind hides one field and locks another: 200
  Budget (Budget for leisure) = 100, disabled
  City = tor of tor|mtl
  Kind = leisure of work|leisure
  Country = ca of ca|fr
a locked field's change, tampered: 400
a hidden field's change, tampered: 400
the kind back: 200
  Reason = a client
  Budget (Budget for work) = 100
  City = tor of tor|mtl
  Kind = work of work|leisure
  Country = ca of ca|fr
a change, and the one that locks its field, at once: 200
  Budget (Budget for leisure) = 250, disabled
  City = tor of tor|mtl
  Kind = leisure of work|leisure
  Country = ca of ca|fr
the kind back again: 200
  Reason = a client
  Budget (Budget for work) = 250
  City = tor of tor|mtl
  Kind = work of work|leisure
  Country = ca of ca|fr
saved with a change its own request locks: 400
another country: 200
  Reason = a client
  Budget (Budget for work) = 250
  City = tor of tor|par
  Kind = work of work|leisure
  Country = fr of ca|fr
saved with a city of the old one: 422
  Reason = a client
  Budget (Budget for work) = 250
  City = tor of tor|par ! This option is no longer available. Choose another.
  Kind = work of work|leisure
  Country = fr of ca|fr
saved with a country and its city at once: 200
  Reason = a client
  Budget (Budget for work) = 250
  City = mtl of tor|mtl
  Kind = work of work|leisure
  Country = ca of ca|fr
stored: 1 Visit, work, ca mtl, a client, 250, Ottawa 1
saved with a city that isn't offered, tampered: 422
  Reason = a client
  Budget (Budget for work) = 250
  City = par of par|tor|mtl ! Must be one of: Toronto, Montréal
  Kind = work of work|leisure
  Country = ca of ca|fr
stored: 1 Visit, work, ca mtl, a client, 250, Ottawa 1
`)
}

// A layout that a change hides or disables keeps the fields inside it from
// being changed, wherever they are.
func TestALayoutLocksItsFields(t *testing.T) {
	a := use(t, "edit", func(def *form.FormDefinitionResolvable[trip]) {
		def.Schema(
			kindSelect(),
			layout.NewCard[trip]("Money").DisabledFn(reads("Kind", "leisure")).Schema(
				layout.NewFieldSet[trip]("Inner").Schema(fields.NewInput[trip]("Budget")),
			),
			layout.NewFieldSet[trip]("Why").HiddenFn(reads("Kind", "leisure")).Schema(fields.NewInput[trip]("Reason")),
			repeater.NewRepeater[trip]("Stops").DisabledFn(reads("Kind", "leisure")).Schema(fields.NewInput[trip]("Place")),
		)
	})
	a.note("locked", a.live("Kind", "leisure"))
	for _, name := range []string{"Budget", "Reason", "Stops[0].Place"} {
		a.note("refreshed with "+name+", tampered", a.post("/form", change(name, "forged")))
		a.note("saved with "+name+", tampered", a.save(change(name, "forged")))
	}
	a.note("a row added, tampered", a.post("/form/live", nil, formstate.StructuralCommand{Type: formstate.StructuralCommandAdd, Path: "Stops"}))
	a.note("saved", a.save(nil))
	a.stored()
	a.want(`
open: 200
  1 rows, add true, remove false, copy false
  Kind = work of work|leisure
  Budget = 100
  Reason = a client
  Stops[0].Place (Place) = Ottawa
locked: 200
  1 rows, add false, remove false, copy false
  Kind = leisure of work|leisure
  Budget = 100, disabled
  Stops[0].Place (Place) = Ottawa, disabled
refreshed with Budget, tampered: 400
saved with Budget, tampered: 400
refreshed with Reason, tampered: 400
saved with Reason, tampered: 400
refreshed with Stops[0].Place, tampered: 400
saved with Stops[0].Place, tampered: 400
a row added, tampered: 200
  1 rows, add false, remove false, copy false
  Kind = leisure of work|leisure
  Budget = 100, disabled
  Stops[0].Place (Place) = Ottawa, disabled
saved: 200
  1 rows, add false, remove false, copy false
  Kind = leisure of work|leisure
  Budget = 100, disabled
  Stops[0].Place (Place) = Ottawa, disabled
stored: 1 Visit, leisure, ca tor, a client, 100, Ottawa 1
`)
}

// A hook's changes show in the answer: those of a chain of fields, and those
// it makes to the record.
func TestHooksChangeWhatTheAnswerShows(t *testing.T) {
	a := use(t, "edit", func(def *form.FormDefinitionResolvable[trip]) {
		def.Schema(
			fields.NewInput[trip]("Reason").HiddenFn(reads("Budget", "0")).LabelFn(func(ctx tripField) (string, error) {
				record, err := ctx.Record()
				if err != nil {
					return "", err
				}
				return "Why " + record.Name, nil
			}),
			fields.NewInput[trip]("Name").Live().AfterStateUpdated(func(state string, ctx tripField) (string, error) {
				return strings.TrimSpace(state), ctx.Set("City", "for "+state)
			}),
			fields.NewInput[trip]("City").AfterStateUpdated(func(state string, ctx tripField) (string, error) {
				return strings.ToUpper(state), ctx.Set("Budget", map[bool]string{true: "0", false: "50"}[strings.Contains(state, "free")])
			}),
			fields.NewInput[trip]("Budget").AfterStateUpdated(func(state string, ctx tripField) (string, error) {
				record, err := ctx.Record()
				if err != nil {
					return "", err
				}
				renamed := *record
				renamed.Name = "at " + state
				ctx.SetRecord(&renamed)
				return state, nil
			}),
		)
	})
	a.note("a chain", a.live("Name", " Gala"))
	a.note("a chain that hides a field", a.live("Name", "free tour"))
	a.note("the field back", a.live("Name", "Gala"))
	a.note("two at once, one of them live", a.post("/form/live", change("Name", "Two", "Reason", "both")))
	a.note("saved", a.save(nil))
	a.stored()
	a.want(`
open: 200
  Reason (Why Visit) = a client
  Name = Visit
  City = tor
  Budget = 100
a chain: 200
  Reason (Why Visit) = a client
  Name = Gala
  City = FOR GALA
  Budget = 50
a chain that hides a field: 200
  Name = free tour
  City = FOR FREE TOUR
  Budget = 0
the field back: 200
  Reason (Why Visit) = a client
  Name = Gala
  City = FOR GALA
  Budget = 50
two at once, one of them live: 200
  Reason (Why Visit) = both
  Name = Two
  City = FOR TWO
  Budget = 50
saved: 200
  Reason (Why Two) = both
  Name = Two
  City = FOR TWO
  Budget = 50
stored: 1 Two, work, ca FOR TWO, both, 50, Ottawa 1
`)
}

// The hooks of a fill change what the page shows.
func TestFillHooksChangeWhatThePageShows(t *testing.T) {
	schema := func(def *form.FormDefinitionResolvable[trip]) *form.FormDefinitionResolvable[trip] {
		return def.Schema(
			fields.NewInput[trip]("Reason").HiddenFn(reads("Kind", "leisure")).LabelFn(func(ctx tripField) (string, error) {
				record, err := ctx.Record()
				if err != nil {
					return "", err
				}
				return "Why " + record.Name, nil
			}),
			fields.NewInput[trip]("Budget").LabelFn(func(ctx tripField) (string, error) {
				value, _ := ctx.State().Get("Kind")
				return "Budget for " + strings.Join(value.Values(), ""), nil
			}),
			kindSelect(),
		)
	}
	set := func(ctx tripForm) error { return ctx.SetStateValue("Kind", formstate.Present("leisure")) }
	rename := func(ctx tripForm) error {
		record, err := ctx.Record()
		if err != nil {
			return err
		}
		renamed := *record
		renamed.Name = "renamed"
		ctx.SetRecord(&renamed)
		return nil
	}
	want := map[string]string{
		"FillState": `
open: 200
  Budget (Budget for leisure) = 100
  Kind = leisure of work|leisure
`,
		"FillState record": `
open: 200
  Reason (Why renamed) = a client
  Budget (Budget for work) = 100
  Kind = work of work|leisure
`,
		"MutateStateBeforeFill": `
open: 200
  Budget (Budget for leisure) = 100
  Kind = leisure of work|leisure
`,
		"MutateStateBeforeFill record": `
open: 200
  Reason (Why renamed) = a client
  Budget (Budget for work) = 100
  Kind = work of work|leisure
`,
		"AfterFill": `
open: 200
  Budget (Budget for leisure) = 100
  Kind = leisure of work|leisure
`,
		"a field's": `
open: 200
  Budget = 0
`,
		"a field's record": `
open: 200
  Reason (Why Visit) = a client
  Budget = 100
`,
	}
	for name, define := range map[string]func(def *form.FormDefinitionResolvable[trip]){
		"FillState":             func(def *form.FormDefinitionResolvable[trip]) { schema(def).FillState(set) },
		"FillState record":      func(def *form.FormDefinitionResolvable[trip]) { schema(def).FillState(rename) },
		"MutateStateBeforeFill": func(def *form.FormDefinitionResolvable[trip]) { schema(def).MutateStateBeforeFill(set) },
		"MutateStateBeforeFill record": func(def *form.FormDefinitionResolvable[trip]) {
			schema(def).MutateStateBeforeFill(rename)
		},
		"AfterFill": func(def *form.FormDefinitionResolvable[trip]) { schema(def).AfterFill(set) },
		"a field's": func(def *form.FormDefinitionResolvable[trip]) {
			def.Schema(
				fields.NewInput[trip]("Reason").HiddenFn(reads("Budget", "0")),
				fields.NewInput[trip]("Budget").MutateStateBeforeFill(func(state string, ctx tripField) (string, error) { return "0", nil }),
			)
		},
		"a field's record": func(def *form.FormDefinitionResolvable[trip]) {
			schema(def).Schema(
				fields.NewInput[trip]("Reason").LabelFn(func(ctx tripField) (string, error) {
					record, err := ctx.Record()
					if err != nil {
						return "", err
					}
					return "Why " + record.Name, nil
				}),
				fields.NewInput[trip]("Budget").MutateStateBeforeFill(func(state string, ctx tripField) (string, error) {
					record, err := ctx.Record()
					if err != nil {
						return "", err
					}
					renamed := *record
					renamed.Name = "renamed"
					ctx.SetRecord(&renamed)
					return state, nil
				}),
			)
		},
	} {
		t.Run(name, func(t *testing.T) {
			a := use(t, "edit", define)
			a.want(want[name])
		})
	}
}

// A new form's defaults show in every field that reads them, by whichever way
// it reads them.
func TestDefaultsShowInTheFieldsThatReadThem(t *testing.T) {
	a := use(t, "create", func(def *form.FormDefinitionResolvable[trip]) {
		def.Schema(
			fields.NewInput[trip]("Reason").HiddenFn(func(ctx tripField) (bool, error) {
				kind, _ := ctx.State().Get("Kind")
				return strings.Join(kind.Values(), "") != "work", nil
			}).LabelFn(func(ctx tripField) (string, error) {
				kind, err := ctx.Get("Kind")
				return "Why " + kind, err
			}),
			fields.NewInput[trip]("Budget").DefaultValueFn(func(ctx tripField) (string, error) {
				kind, err := ctx.Get("Kind")
				return "for " + kind, err
			}),
			kindSelect().DefaultValue("work"),
			fields.NewInput[trip]("Name").DefaultValue("New trip"),
			repeater.NewRepeater[trip]("Stops").MinCount(1).Schema(fields.NewInput[trip]("Place").DefaultValue("Hull")),
		)
	})
	a.note("another kind", a.live("Kind", "leisure"))
	a.note("a row added", a.post("/form/live", nil, formstate.StructuralCommand{Type: formstate.StructuralCommandAdd, Path: "Stops"}))
	a.note("saved", a.save(nil))
	a.stored()
	a.want(`
open: 200
  1 rows, add true, remove false, copy false
  Reason (Why work) =
  Budget = for work
  Kind = work of work|leisure
  Name = New trip
  Stops[0].Place (Place) = Hull
another kind: 200
  1 rows, add true, remove false, copy false
  Budget = for work
  Kind = leisure of work|leisure
  Name = New trip
  Stops[0].Place (Place) = Hull
a row added: 200
  2 rows, add true, remove false, copy false
  Budget = for work
  Kind = leisure of work|leisure
  Name = New trip
  Stops[0].Place (Place) = Hull
  Stops[1].Place (Place) = Hull
saved: 200
  1 rows, add true, remove false, copy false
  Reason (Why work) =
  Budget = for work
  Kind = work of work|leisure
  Name = New trip
  Stops[0].Place (Place) = Hull
stored: 1 Visit, work, ca tor, a client, 100, Ottawa 1
stored: 2 New trip, leisure,  , , for work, Hull , Hull
`)
}

// A form that stays after its action shows what the action left: the record it
// stored, and the state it and the hook after it set.
func TestAFormThatStaysShowsWhatItsActionLeft(t *testing.T) {
	schema := func(def *form.FormDefinitionResolvable[trip]) *form.FormDefinitionResolvable[trip] {
		return def.Schema(
			fields.NewInput[trip]("Name").MaxLength(40),
			fields.NewInput[trip]("Budget").DisabledFn(func(ctx tripField) (bool, error) {
				record, err := ctx.Record()
				return err == nil && record.Kind == "closed", nil
			}).LabelFn(func(ctx tripField) (string, error) {
				record, err := ctx.Record()
				if err != nil {
					return "", err
				}
				return "Budget of " + record.Name, nil
			}),
		).SubmitLabelFn(func(ctx tripForm) (string, error) {
			record, err := ctx.Record()
			if err != nil {
				return "", err
			}
			return "Save " + record.Name, nil
		})
	}
	closes := func(ctx tripForm) error {
		saved, err := ctx.Save()
		if err != nil {
			return err
		}
		saved.Kind = "closed"
		saved.Name += " (closed)"
		ctx.SetRecord(saved)
		return nil
	}
	own := func(ctx tripForm) error {
		model, err := ctx.FormModel()
		if err != nil {
			return err
		}
		model.Kind = "closed"
		ctx.SetRecord(model)
		return nil
	}
	want := map[string]string{
		"saved": `
open: 200
  Name = Visit
  Budget (Budget of Visit) = 100
  [Save Visit]
submitted: 200
  Name = Trip
  Budget (Budget of Trip) = 100
  [Save Trip]
stored: 1 Trip, work, ca tor, a client, 100, Ottawa 1
submitted again: 200
  Name = Trip 2
  Budget (Budget of Trip 2) = 100
  [Save Trip 2]
stored: 1 Trip 2, work, ca tor, a client, 100, Ottawa 1
`,
		"closed": `
open: 200
  Name = Visit
  Budget (Budget of Visit) = 100
  [Save Visit]
submitted: 200
  Name = Trip
  Budget (Budget of Trip (closed)) = 100, disabled
  [Save Trip (closed)]
stored: 1 Trip, work, ca tor, a client, 100, Ottawa 1
submitted again: 200
  Name = Trip 2
  Budget (Budget of Trip 2 (closed)) = 100, disabled
  [Save Trip 2 (closed)]
stored: 1 Trip 2, work, ca tor, a client, 100, Ottawa 1
`,
		"its own": `
open: 200
  Name = Visit
  Budget (Budget of Visit) = 100
  [Save Visit]
submitted: 200
  Name = Trip
  Budget (Budget of Visit) = 100
  [Save Visit]
stored: 1 Visit, work, ca tor, a client, 100, Ottawa 1
submitted again: 200
  Name = Trip 2
  Budget (Budget of Visit) = 100
  [Save Visit]
stored: 1 Visit, work, ca tor, a client, 100, Ottawa 1
`,
		"state set": `
open: 200
  Name = Visit
  Budget (Budget of Visit) = 100
  [Save Visit]
submitted: 200
  Name = Trip
  Budget (Budget of Trip) = after
  [Save Trip]
stored: 1 Trip, work, ca tor, a client, 100, Ottawa 1
submitted again: 200
  Name = Trip 2
  Budget (Budget of Trip 2) = after
  [Save Trip 2]
stored: 1 Trip 2, work, ca tor, a client, after, Ottawa 1
`,
		"before": `
open: 200
  Name = Visit
  Budget (Budget of Visit) = 100
  [Save Visit]
submitted: 200
  Name = Trip
  Budget (Budget of Trip) = before
  [Save Trip]
stored: 1 Trip, work, ca tor, a client, before, Ottawa 1
submitted again: 200
  Name = Trip 2
  Budget (Budget of Trip 2) = before
  [Save Trip 2]
stored: 1 Trip 2, work, ca tor, a client, before, Ottawa 1
`,
		"refused": `
open: 200
  Name = Visit
  Budget (Budget of Visit) = 100
  [Save Visit]
submitted: 422
  Name = long long long long long long long long long  ! Maximum number of characters: 40
  Budget (Budget of renamed) = 100
  [Save renamed]
stored: 1 Visit, work, ca tor, a client, 100, Ottawa 1
submitted again: 422
  Name = long long long long long long long long long  ! Maximum number of characters: 40
  Budget (Budget of renamed) = 100
  [Save renamed]
stored: 1 Visit, work, ca tor, a client, 100, Ottawa 1
`,
		"reloads": `
open: 200
  Name = Visit
  Budget (Budget of Visit) = 100
  [Save Visit]
submitted: 200 HX-Location {"path":"/trips/trips/1/edit","swap":"innerMorph","target":"#content"}
stored: 1 Trip, work, ca tor, a client, 100, Ottawa 1
submitted again: 200 HX-Location {"path":"/trips/trips/1/edit","swap":"innerMorph","target":"#content"}
stored: 1 Trip 2, work, ca tor, a client, 100, Ottawa 1
`,
		"validated": `
open: 200
  Name = Visit
  Budget (Budget of Visit) = 100
  [Save Visit]
submitted: 200
  Name = Trip
  Budget (Budget of Trip) = mutated
  [Save Trip]
stored: 1 Trip, work, ca tor, a client, mutated, Ottawa 1
submitted again: 200
  Name = Trip 2
  Budget (Budget of Trip 2) = mutated
  [Save Trip 2]
stored: 1 Trip 2, work, ca tor, a client, mutated, Ottawa 1
`,
		"disabled by its save": `
open: 200
  Name = Visit
  Budget (Budget of Visit) = 100
  [Save Visit]
submitted: 200
  Name = Trip, disabled
  Budget (Budget of Trip (closed)) = 100, disabled
stored: 1 Trip, work, ca tor, a client, 100, Ottawa 1
submitted again: 400
stored: 1 Trip, work, ca tor, a client, 100, Ottawa 1
`,
	}
	for name, define := range map[string]func(def *form.FormDefinitionResolvable[trip]){
		"saved": func(def *form.FormDefinitionResolvable[trip]) { schema(def) },
		"closed": func(def *form.FormDefinitionResolvable[trip]) {
			schema(def).Action(closes)
		},
		"its own": func(def *form.FormDefinitionResolvable[trip]) { schema(def).Action(own) },
		"state set": func(def *form.FormDefinitionResolvable[trip]) {
			schema(def).AfterAction(func(ctx tripForm) error { return ctx.SetStateValue("Budget", formstate.Present("after")) })
		},
		"before": func(def *form.FormDefinitionResolvable[trip]) {
			schema(def).BeforeAction(func(ctx tripForm) error { return ctx.SetStateValue("Budget", formstate.Present("before")) })
		},
		"refused": func(def *form.FormDefinitionResolvable[trip]) {
			schema(def).MutateStateBeforeValidation(func(ctx tripForm) error {
				record, err := ctx.Record()
				if err != nil {
					return err
				}
				renamed := *record
				renamed.Name = "renamed"
				ctx.SetRecord(&renamed)
				return ctx.SetStateValue("Name", formstate.Present(strings.Repeat("long ", 9)))
			})
		},
		"reloads": func(def *form.FormDefinitionResolvable[trip]) { schema(def).RerenderAfterSubmit(false) },
		"validated": func(def *form.FormDefinitionResolvable[trip]) {
			schema(def).MutateStateBeforeValidation(func(ctx tripForm) error {
				return ctx.SetStateValue("Budget", formstate.Present("mutated"))
			})
		},
		"disabled by its save": func(def *form.FormDefinitionResolvable[trip]) {
			schema(def).Action(closes).DisabledFn(func(ctx tripForm) (bool, error) {
				record, err := ctx.Record()
				return err == nil && record != nil && record.Kind == "closed", nil
			})
		},
	} {
		t.Run(name, func(t *testing.T) {
			a := use(t, "edit", define)
			a.note("submitted", a.save(change("Name", "Trip")))
			a.stored()
			a.note("submitted again", a.save(change("Name", "Trip 2")))
			a.stored()
			a.want(want[name])
		})
	}
}

// The settings of a form follow its state as its fields do.
func TestAFormsSettingsFollowItsState(t *testing.T) {
	a := use(t, "edit", func(def *form.FormDefinitionResolvable[trip]) {
		held := func(ctx tripForm, name string) string {
			value, _ := ctx.State().Get(name)
			return strings.Join(value.Values(), "")
		}
		def.Schema(
			kindSelect().AfterStateUpdated(func(state string, ctx tripField) (string, error) {
				if budget, _ := ctx.Get("Budget"); budget == "back" {
					return "work", nil
				}
				return state, nil
			}),
			fields.NewInput[trip]("Budget").Live(),
			fields.NewTime[trip]("When"),
		).SubmitLabelFn(func(ctx tripForm) (string, error) {
			return "Save for " + held(ctx, "Kind") + " on " + ctx.FormValues().Get("When") + " held as " + held(ctx, "When"), nil
		}).DisabledFn(func(ctx tripForm) (bool, error) {
			return held(ctx, "Budget") == "0", nil
		})
	})
	a.note("another kind", a.live("Kind", "leisure"))
	a.note("another date", a.post("/form/live", change("Budget", "5", "When", "2026-12-31T00:00:00.000")))
	a.note("a time that isn't one", a.post("/form/live", change("Budget", "6", "When", "soon")))
	a.note("refreshed with a date", a.post("/form", change("When", "2027-01-02T10:30:00.000")))
	a.note("a hook sets it back", a.post("/form/live", change("Budget", "back", "Kind", "leisure")))
	a.note("refreshed with another", a.post("/form", change("Kind", "leisure", "Budget", "7")))
	a.note("refused", a.save(change("Kind", "neither")))
	a.note("a change that disables the form", a.post("/form", change("Budget", "0")))
	a.note("saved while it is disabled", a.save(change("Kind", "work")))
	a.stored()
	a.want(`
open: 200
  Kind = work of work|leisure
  Budget = 100
  [Save for work on 2026-12-24T00:00:00.000 held as 2026-12-24T00:00:00Z]
another kind: 200
  Kind = leisure of work|leisure
  Budget = 100
  [Save for leisure on 2026-12-24T00:00:00.000 held as 2026-12-24T00:00:00Z]
another date: 200
  Kind = leisure of work|leisure
  Budget = 5
  [Save for leisure on 2026-12-31T00:00:00.000 held as 2026-12-31T00:00:00Z]
a time that isn't one: 422
  Kind = leisure of work|leisure
  Budget = 6
  [Save for leisure on soon held as]
refreshed with a date: 200
  Kind = leisure of work|leisure
  Budget = 6
  [Save for leisure on 2027-01-02T00:00:00Z held as 2027-01-02T00:00:00Z]
a hook sets it back: 200
  Kind = leisure of work|leisure
  Budget = back
  [Save for leisure on 2027-01-02T00:00:00.000 held as 2027-01-02T00:00:00Z]
refreshed with another: 200
  Kind = leisure of work|leisure
  Budget = 7
  [Save for leisure on 2027-01-02T00:00:00Z held as 2027-01-02T00:00:00Z]
refused: 422
  Kind = neither of neither|work|leisure ! Must be one of: Work, Leisure
  Budget = 7
  [Save for neither on 2027-01-02T00:00:00.000 held as 2027-01-02T00:00:00Z]
a change that disables the form: 200
  Kind = neither of neither|work|leisure, disabled
  Budget = 0, disabled
saved while it is disabled: 400
stored: 1 Visit, work, ca tor, a client, 100, Ottawa 1
`)
}

// A row is added, removed, copied or moved when the page allowed it and the
// form still does with the changes of the same request. Otherwise a live update
// leaves it out and shows the rest.
func TestRowsFollowTheRepeatersLimits(t *testing.T) {
	limit := func(work, leisure int) func(ctx tripForm) (int, error) {
		return func(ctx tripForm) (int, error) {
			value, _ := ctx.State().Get("Kind")
			if strings.Join(value.Values(), "") == "leisure" {
				return leisure, nil
			}
			return work, nil
		}
	}
	rows := func() *repeater.RepeaterResolvable[trip] {
		return repeater.NewRepeater[trip]("Stops").MinCountFn(limit(1, 0)).MaxCountFn(limit(2, 3)).Deletable().Reorderable().Duplicable().
			Schema(fields.NewInput[trip]("Place"), fields.NewInput[trip]("Night").DisabledFn(reads("Place", "Hull")).DefaultValue("one"))
	}
	want := map[string]string{
		"alone": `
open: 200
  1 rows, add true, remove false, copy true
  Kind = work of work|leisure
  Stops[0].Place (Place) = Ottawa
  Stops[0].Night (Night) = 1
removed at the minimum: 200
  1 rows, add true, remove false, copy true
  Kind = work of work|leisure
  Stops[0].Place (Place) = Ottawa
  Stops[0].Night (Night) = 1
added: 200
  2 rows, add false, remove true, copy false
  Kind = work of work|leisure
  Stops[0].Place (Place) = Ottawa
  Stops[0].Night (Night) = 1
  Stops[1].Place (Place) =
  Stops[1].Night (Night) = one
added at the maximum: 200
  2 rows, add false, remove true, copy false
  Kind = work of work|leisure
  Stops[0].Place (Place) = Ottawa
  Stops[0].Night (Night) = 1
  Stops[1].Place (Place) =
  Stops[1].Night (Night) = one
a change that allows more: 200
  2 rows, add true, remove true, copy true
  Kind = leisure of work|leisure
  Stops[0].Place (Place) = Ottawa
  Stops[0].Night (Night) = 1
  Stops[1].Place (Place) =
  Stops[1].Night (Night) = one
added with the change that forbids it: 200
  2 rows, add false, remove true, copy false
  Kind = work of work|leisure
  Stops[0].Place (Place) = Ottawa
  Stops[0].Night (Night) = 1
  Stops[1].Place (Place) =
  Stops[1].Night (Night) = one
allowed again: 200
  2 rows, add true, remove true, copy true
  Kind = leisure of work|leisure
  Stops[0].Place (Place) = Ottawa
  Stops[0].Night (Night) = 1
  Stops[1].Place (Place) =
  Stops[1].Night (Night) = one
two added, one past the maximum: 200
  3 rows, add false, remove true, copy false
  Kind = leisure of work|leisure
  Stops[0].Place (Place) = Ottawa
  Stops[0].Night (Night) = 1
  Stops[1].Place (Place) =
  Stops[1].Night (Night) = one
  Stops[2].Place (Place) =
  Stops[2].Night (Night) = one
one removed: 200
  2 rows, add true, remove true, copy true
  Kind = leisure of work|leisure
  Stops[0].Place (Place) = Ottawa
  Stops[0].Night (Night) = 1
  Stops[1].Place (Place) =
  Stops[1].Night (Night) = one
copied with a change to it: 200
  3 rows, add false, remove true, copy false
  Kind = leisure of work|leisure
  Stops[0].Place (Place) = Hull
  Stops[0].Night (Night) = 3, disabled
  Stops[1].Place (Place) = Hull
  Stops[1].Night (Night) = one, disabled
  Stops[2].Place (Place) =
  Stops[2].Night (Night) = one
moved: 200
  3 rows, add false, remove true, copy false
  Kind = leisure of work|leisure
  Stops[0].Place (Place) =
  Stops[0].Night (Night) = one
  Stops[1].Place (Place) = Hull
  Stops[1].Night (Night) = 3, disabled
  Stops[2].Place (Place) = Hull
  Stops[2].Night (Night) = one, disabled
two removed: 200
  1 rows, add true, remove true, copy true
  Kind = leisure of work|leisure
  Stops[0].Place (Place) = Hull
  Stops[0].Night (Night) = one, disabled
removed with the change that forbids it: 200
  1 rows, add true, remove false, copy true
  Kind = work of work|leisure
  Stops[0].Place (Place) = Hull
  Stops[0].Night (Night) = one, disabled
allowed again: 200
  1 rows, add true, remove true, copy true
  Kind = leisure of work|leisure
  Stops[0].Place (Place) = Hull
  Stops[0].Night (Night) = one, disabled
the last removed: 200
  Kind = leisure of work|leisure
saved with the change that needs one: 400
saved: 200
  Kind = leisure of work|leisure
stored: 1 Visit, leisure, ca tor, a client, 100
`,
		"in a tab": `
open: 200
  1 rows, add true, remove false, copy true
  Kind = work of work|leisure
  Stops[0].Place (Place) = Ottawa
  Stops[0].Night (Night) = 1
removed at the minimum: 200
  1 rows, add true, remove false, copy true
  Kind = work of work|leisure
  Stops[0].Place (Place) = Ottawa
  Stops[0].Night (Night) = 1
added: 200
  2 rows, add false, remove true, copy false
  Kind = work of work|leisure
  Stops[0].Place (Place) = Ottawa
  Stops[0].Night (Night) = 1
  Stops[1].Place (Place) =
  Stops[1].Night (Night) = one
added at the maximum: 200
  2 rows, add false, remove true, copy false
  Kind = work of work|leisure
  Stops[0].Place (Place) = Ottawa
  Stops[0].Night (Night) = 1
  Stops[1].Place (Place) =
  Stops[1].Night (Night) = one
a change that allows more: 200
  2 rows, add true, remove true, copy true
  Kind = leisure of work|leisure
  Stops[0].Place (Place) = Ottawa
  Stops[0].Night (Night) = 1
  Stops[1].Place (Place) =
  Stops[1].Night (Night) = one
added with the change that forbids it: 200
  2 rows, add false, remove true, copy false
  Kind = work of work|leisure
  Stops[0].Place (Place) = Ottawa
  Stops[0].Night (Night) = 1
  Stops[1].Place (Place) =
  Stops[1].Night (Night) = one
allowed again: 200
  2 rows, add true, remove true, copy true
  Kind = leisure of work|leisure
  Stops[0].Place (Place) = Ottawa
  Stops[0].Night (Night) = 1
  Stops[1].Place (Place) =
  Stops[1].Night (Night) = one
two added, one past the maximum: 200
  3 rows, add false, remove true, copy false
  Kind = leisure of work|leisure
  Stops[0].Place (Place) = Ottawa
  Stops[0].Night (Night) = 1
  Stops[1].Place (Place) =
  Stops[1].Night (Night) = one
  Stops[2].Place (Place) =
  Stops[2].Night (Night) = one
one removed: 200
  2 rows, add true, remove true, copy true
  Kind = leisure of work|leisure
  Stops[0].Place (Place) = Ottawa
  Stops[0].Night (Night) = 1
  Stops[1].Place (Place) =
  Stops[1].Night (Night) = one
copied with a change to it: 200
  3 rows, add false, remove true, copy false
  Kind = leisure of work|leisure
  Stops[0].Place (Place) = Hull
  Stops[0].Night (Night) = 3, disabled
  Stops[1].Place (Place) = Hull
  Stops[1].Night (Night) = one, disabled
  Stops[2].Place (Place) =
  Stops[2].Night (Night) = one
moved: 200
  3 rows, add false, remove true, copy false
  Kind = leisure of work|leisure
  Stops[0].Place (Place) =
  Stops[0].Night (Night) = one
  Stops[1].Place (Place) = Hull
  Stops[1].Night (Night) = 3, disabled
  Stops[2].Place (Place) = Hull
  Stops[2].Night (Night) = one, disabled
two removed: 200
  1 rows, add true, remove true, copy true
  Kind = leisure of work|leisure
  Stops[0].Place (Place) = Hull
  Stops[0].Night (Night) = one, disabled
removed with the change that forbids it: 200
  1 rows, add true, remove false, copy true
  Kind = work of work|leisure
  Stops[0].Place (Place) = Hull
  Stops[0].Night (Night) = one, disabled
allowed again: 200
  1 rows, add true, remove true, copy true
  Kind = leisure of work|leisure
  Stops[0].Place (Place) = Hull
  Stops[0].Night (Night) = one, disabled
the last removed: 200
  Kind = leisure of work|leisure
saved with the change that needs one: 400
saved: 200
  Kind = leisure of work|leisure
stored: 1 Visit, leisure, ca tor, a client, 100
`,
	}
	for name, define := range map[string]func(def *form.FormDefinitionResolvable[trip]){
		"alone": func(def *form.FormDefinitionResolvable[trip]) { def.Schema(kindSelect(), rows()) },
		"in a tab": func(def *form.FormDefinitionResolvable[trip]) {
			def.Schema(kindSelect(), tabs.NewTabContainer[trip]("Parts").Schema(tabs.NewTab[trip]("Route").Schema(rows())))
		},
	} {
		t.Run(name, func(t *testing.T) {
			a := use(t, "edit", define)
			add := formstate.StructuralCommand{Type: formstate.StructuralCommandAdd, Path: "Stops"}
			remove := func(row int) formstate.StructuralCommand {
				return formstate.StructuralCommand{Type: formstate.StructuralCommandRemove, Path: "Stops", ItemID: a.item(row)}
			}
			a.note("removed at the minimum", a.post("/form/live", nil, remove(0)))
			a.note("added", a.post("/form/live", nil, add))
			a.note("added at the maximum", a.post("/form/live", nil, add))
			a.note("a change that allows more", a.live("Kind", "leisure"))
			a.note("added with the change that forbids it", a.post("/form/live", change("Kind", "work"), add))
			a.note("allowed again", a.live("Kind", "leisure"))
			a.note("two added, one past the maximum", a.post("/form/live", nil, add, add))
			a.note("one removed", a.post("/form/live", nil, remove(2)))
			a.note("copied with a change to it", a.post("/form/live", change("Stops[0].Place", "Hull", "Stops[0].Night", "3"),
				formstate.StructuralCommand{Type: formstate.StructuralCommandDuplicate, Path: "Stops", ItemID: a.item(0)}))
			a.note("moved", a.post("/form/live", nil,
				formstate.StructuralCommand{Type: formstate.StructuralCommandReorder, Path: "Stops", Order: []string{a.item(2), a.item(0), a.item(1)}}))
			a.note("two removed", a.post("/form/live", nil, remove(0), remove(1)))
			a.note("removed with the change that forbids it", a.post("/form/live", change("Kind", "work"), remove(0)))
			a.note("allowed again", a.live("Kind", "leisure"))
			a.note("the last removed", a.post("/form/live", nil, remove(0)))
			a.note("saved with the change that needs one", a.save(change("Kind", "work")))
			a.note("saved", a.save(nil))
			a.stored()
			a.want(want[name])
		})
	}
}

// A search and an upload are refused for a field that is hidden or locked as
// the form stands, itself or by a layout around it.
func TestASearchAndAnUploadAreHeldToTheirField(t *testing.T) {
	leisure := reads(top+"Kind", "leisure")
	for name, lock := range map[string]func(card *layout.CardResolvable[trip], inner *layout.FieldSetResolvable[trip], city *fields.SelectResolvable[trip], file *fields.FileUploadResolvable[trip]){
		"hidden": func(_ *layout.CardResolvable[trip], _ *layout.FieldSetResolvable[trip], city *fields.SelectResolvable[trip], file *fields.FileUploadResolvable[trip]) {
			city.HiddenFn(leisure)
			file.HiddenFn(leisure)
		},
		"disabled": func(_ *layout.CardResolvable[trip], _ *layout.FieldSetResolvable[trip], city *fields.SelectResolvable[trip], file *fields.FileUploadResolvable[trip]) {
			city.DisabledFn(leisure)
			file.DisabledFn(leisure)
		},
		"read-only": func(_ *layout.CardResolvable[trip], _ *layout.FieldSetResolvable[trip], city *fields.SelectResolvable[trip], file *fields.FileUploadResolvable[trip]) {
			city.ReadOnlyFn(leisure)
			file.ReadOnlyFn(leisure)
		},
		"in a hidden card": func(card *layout.CardResolvable[trip], _ *layout.FieldSetResolvable[trip], _ *fields.SelectResolvable[trip], _ *fields.FileUploadResolvable[trip]) {
			card.HiddenFn(leisure)
		},
		"in a disabled card": func(card *layout.CardResolvable[trip], _ *layout.FieldSetResolvable[trip], _ *fields.SelectResolvable[trip], _ *fields.FileUploadResolvable[trip]) {
			card.DisabledFn(leisure)
		},
		"in a disabled fieldset": func(_ *layout.CardResolvable[trip], inner *layout.FieldSetResolvable[trip], _ *fields.SelectResolvable[trip], _ *fields.FileUploadResolvable[trip]) {
			inner.DisabledFn(leisure)
		},
	} {
		t.Run(name, func(t *testing.T) {
			directory := t.TempDir()
			a := use(t, "edit", func(def *form.FormDefinitionResolvable[trip]) {
				city := fields.NewSelect[trip]("City").Searchable().SearchResultsUsing(func(ctx *ctxform.SelectSearch) ([]tripPair, error) {
					return []tripPair{{Key: "tor", Value: "Toronto for " + ctx.Search}}, nil
				})
				file := fields.NewFileUpload[trip]("Reason", files.NewLocalFileUploader(filepath.Join(directory, "waiting"), filepath.Join(directory, "stored"), false)).Path("reasons")
				inner := layout.NewFieldSet[trip]("Inner").Schema(city, file)
				card := layout.NewCard[trip]("Card").Schema(inner)
				lock(card, inner, city, file)
				def.Schema(kindSelect(), card)
			})
			ask := func() string {
				return fmt.Sprintf("search %d, upload %d", a.search("City", "x").Code, a.upload("Reason", "plan.txt").Code)
			}
			if got := ask(); got != "search 200, upload 200" {
				t.Errorf("before the change: %s", got)
			}
			a.take(a.live("Kind", "leisure"))
			if got := ask(); got != "search 403, upload 400" {
				t.Errorf("once locked: %s", got)
			}
			a.take(a.live("Kind", "work"))
			if got := ask(); got != "search 200, upload 200" {
				t.Errorf("once back: %s", got)
			}
		})
	}
}

// An upload's rule may read the form's fields and its model.
func TestAnUploadsRuleReadsTheForm(t *testing.T) {
	directory := t.TempDir()
	a := use(t, "edit", func(def *form.FormDefinitionResolvable[trip]) {
		def.Schema(
			kindSelect(),
			fields.NewSelect[trip]("City").Native().Options([]tripPair{{Key: "tor", Value: "Toronto"}, {Key: "mtl", Value: "Montréal"}}),
			fields.NewFileUpload[trip]("Reason", files.NewLocalFileUploader(filepath.Join(directory, "waiting"), filepath.Join(directory, "stored"), false)).
				Path("reasons").FileRules(&rules.FileRule{ValidationCallback: func(ctx ctxrules.ICtxRule, _ []rules.FileRuleData) error {
				field := ctx.(tripField)
				model, err := field.FormModel()
				if err != nil {
					return err
				}
				city, err := field.Get("City")
				if err != nil {
					return err
				}
				return rules.NewValidationError("a " + model.Kind + " trip to " + model.City + " and " + city)
			}}),
		)
	})
	a.take(a.post("/form/live", change("City", "mtl", "Kind", "leisure")))
	response := a.upload("Reason", "plan.txt")
	if got := fmt.Sprint(response.Code, " ", strings.TrimSpace(response.Body.String())); got != "400 a leisure trip to mtl and mtl" {
		t.Errorf("the upload answered %q", got)
	}
}

// Callbacks that reach beyond their own field while it resolves: one that
// sets another field, two that read each other, one that reads the model.
func TestCallbacksThatReachBeyondTheirField(t *testing.T) {
	a := use(t, "edit", func(def *form.FormDefinitionResolvable[trip]) {
		def.Schema(
			fields.NewInput[trip]("Name").Live().HiddenFn(func(ctx tripField) (bool, error) {
				if kind, _ := ctx.GetRaw("Kind"); kind == "leisure" {
					_ = ctx.Set("Budget", "0")
				}
				return false, nil
			}),
			kindSelect(),
			fields.NewInput[trip]("Budget").LabelFn(func(ctx tripField) (string, error) {
				reason, err := ctx.GetRaw("Reason")
				return "Budget, " + reason, err
			}).DisabledFn(func(ctx tripField) (bool, error) {
				reason, err := ctx.GetRaw("Reason")
				return reason == "locked", err
			}),
			fields.NewInput[trip]("Reason").LabelFn(func(ctx tripField) (string, error) {
				budget, err := ctx.GetRaw("Budget")
				return "Why, " + budget, err
			}),
		)
	})
	a.note("a callback sets another field", a.live("Kind", "leisure"))
	a.note("a live field and another", a.post("/form/live", change("Budget", "5", "Name", "Two")))
	a.note("locked by a value of its request", a.post("/form/live", change("Budget", "6", "Reason", "locked", "Name", "Three")))
	a.note("saved", a.save(change("Kind", "work")))
	a.note("saved with a locked field's change, tampered", a.save(change("Budget", "7")))
	a.stored()
	a.want(`
open: 200
  Name = Visit
  Kind = work of work|leisure
  Budget (Budget, a client) = 100
  Reason (Why, 100) = a client
a callback sets another field: 200
  Name = Visit
  Kind = leisure of work|leisure
  Budget (Budget, a client) = 0
  Reason (Why, 0) = a client
a live field and another: 200
  Name = Two
  Kind = leisure of work|leisure
  Budget (Budget, a client) = 0
  Reason (Why, 0) = a client
locked by a value of its request: 200
  Name = Three
  Kind = leisure of work|leisure
  Budget (Budget, locked) = 0, disabled
  Reason (Why, 0) = locked
saved: 200
  Name = Three
  Kind = work of work|leisure
  Budget (Budget, locked) = 0, disabled
  Reason (Why, 0) = locked
saved with a locked field's change, tampered: 400
stored: 1 Three, work, ca tor, locked, 100, Ottawa 1
`)
}

// Several live fields change in one request: each runs its own hook, whatever
// the others hold.
func TestSeveralLiveFieldsChangeAtOnce(t *testing.T) {
	a := use(t, "edit", func(def *form.FormDefinitionResolvable[trip]) {
		def.Schema(
			fields.NewInput[trip]("Budget").Integer().Live().AfterStateUpdated(func(state string, ctx tripField) (string, error) {
				return state, ctx.Set("Reason", "for "+state)
			}),
			fields.NewInput[trip]("City").Required().Live(),
			fields.NewInput[trip]("Name").Live().AfterStateUpdated(func(state string, ctx tripField) (string, error) {
				reason, err := ctx.GetRaw("Reason")
				return strings.ToUpper(state), errors.Join(err, ctx.Set("Reason", reason+", "+state))
			}),
			fields.NewInput[trip]("Reason"),
		)
	})
	a.note("two with hooks", a.post("/form/live", change("Budget", "5", "Name", "two")))
	a.note("one that can't hold its value", a.post("/form/live", change("Budget", "x", "Name", "three")))
	a.note("one empty without a hook", a.post("/form/live", change("City", "", "Name", "four")))
	a.note("filled again", a.live("City", "Hull"))
	a.note("all well", a.post("/form/live", change("Budget", "6", "City", "Hull", "Name", "five")))
	a.note("saved", a.save(nil))
	a.stored()
	a.want(`
open: 200
  Budget = 100
  City = tor
  Name = Visit
  Reason = a client
two with hooks: 200
  Budget = 5
  City = tor
  Name = TWO
  Reason = for 5
one that can't hold its value: 422
  Budget = x ! Must be an integer
  City = tor
  Name = THREE
  Reason = for 5, three
one empty without a hook: 422
  Budget = x ! Must be an integer
  City = ! This field is required
  Name = FOUR
  Reason = for 5, three, four
filled again: 422
  Budget = x ! Must be an integer
  City = Hull
  Name = FOUR
  Reason = for 5, three, four
all well: 200
  Budget = 6
  City = Hull
  Name = FIVE
  Reason = for 6
saved: 200
  Budget = 6
  City = Hull
  Name = FIVE
  Reason = for 6
stored: 1 FIVE, work, ca Hull, for 6, 6, Ottawa 1
`)
}

// A page's fields can read the form's model while they resolve; those of a
// live update, which has none until they have, can't.
func TestAPageGivesItsFieldsTheModel(t *testing.T) {
	want := map[string]string{
		"create": `
open: 200
  Budget (for New trip, work) =
  Kind = work of work|leisure
  Name = New trip
another kind: 200
  Budget (no model) =
  Kind = leisure of work|leisure
  Name = New trip
`,
		"edit": `
open: 200
  Budget (for Visit, work) = 100
  Kind = work of work|leisure
  Name = Visit
another kind: 200
  Budget (no model) = 100
  Kind = leisure of work|leisure
  Name = Visit
`,
	}
	for _, operation := range []string{"create", "edit"} {
		t.Run(operation, func(t *testing.T) {
			a := use(t, operation, func(def *form.FormDefinitionResolvable[trip]) {
				def.Schema(
					fields.NewInput[trip]("Budget").LabelFn(func(ctx tripField) (string, error) {
						model, err := ctx.FormModel()
						if err != nil {
							return "no model", nil
						}
						return "for " + model.Name + ", " + model.Kind, nil
					}),
					kindSelect().DefaultValue("work"),
					fields.NewInput[trip]("Name").DefaultValue("New trip"),
				)
			})
			a.note("another kind", a.live("Kind", "leisure"))
			a.want(want[operation])
		})
	}
}

// A search asks about its own field. Another field whose callback fails, or
// the select's first options that can't be had, don't stop it.
func TestASearchNeedsOnlyItsOwnField(t *testing.T) {
	down := false
	a := use(t, "edit", func(def *form.FormDefinitionResolvable[trip]) {
		def.Schema(
			fields.NewInput[trip]("Name").HiddenFn(func(tripField) (bool, error) {
				if down {
					return false, errors.New("the names can't be read")
				}
				return false, nil
			}),
			fields.NewSelect[trip]("City").Searchable().SearchResultsUsing(func(ctx *ctxform.SelectSearch) ([]tripPair, error) {
				if down && ctx.Search == "" {
					return nil, errors.New("too many cities to list")
				}
				return []tripPair{{Key: "tor", Value: "Toronto"}}, nil
			}),
		)
	})
	down = true
	if response := a.search("City", "tor"); response.Code != http.StatusOK || !strings.Contains(response.Body.String(), "Toronto") {
		t.Errorf("the search answered %d: %s", response.Code, response.Body)
	}
	if response := a.search("City", ""); response.Code != http.StatusInternalServerError {
		t.Errorf("a search that fails answered %d", response.Code)
	}
}

// A live field without a hook of its own doesn't stop another's: what it
// holds may be refused, and the hook still runs.
func TestAFieldWithoutAHookLeavesTheOthersTheirs(t *testing.T) {
	a := use(t, "edit", func(def *form.FormDefinitionResolvable[trip]) {
		def.Schema(
			fields.NewInput[trip]("Name").Live().AfterStateUpdated(func(state string, ctx tripField) (string, error) {
				return state, ctx.Set("Budget", "for "+state)
			}),
			fields.NewInput[trip]("Budget"),
			fields.NewInput[trip]("Reason").Required().Live(),
		)
	})
	a.note("both changed, the one without a hook emptied last", a.post("/form/live", change("Name", "Gala", "Reason", "")))
	a.want(`
open: 200
  Name = Visit
  Budget = 100
  Reason = a client
both changed, the one without a hook emptied last: 422
  Name = Gala
  Budget = for Gala
  Reason = ! This field is required
`)
}

// A save whose form doesn't stay asks its fields nothing once it is stored: a
// callback that fails by then would answer it with an error.
func TestAStoredSaveDoesNotFailOnItsFields(t *testing.T) {
	for name, after := range map[string]func(ctx tripForm){
		"the page reloads":               func(tripForm) {},
		"its hook leads to another page": func(ctx tripForm) { ctx.Redirect("trips") },
	} {
		t.Run(name, func(t *testing.T) {
			stored := false
			a := use(t, "edit", func(def *form.FormDefinitionResolvable[trip]) {
				def.Schema(fields.NewInput[trip]("Name").LabelFn(func(tripField) (string, error) {
					if stored {
						return "", errors.New("the names can't be read")
					}
					return "Name", nil
				})).RerenderAfterSubmit(name != "the page reloads").AfterAction(func(ctx tripForm) error {
					stored = true
					after(ctx)
					return nil
				})
			})
			if response := a.save(change("Name", "Gala")); response.Code != http.StatusOK || response.Header().Get("HX-Location")+response.Header().Get("HX-Refresh") == "" {
				t.Errorf("the save answered %d, %v: %s", response.Code, response.Header(), response.Body)
			}
			if name := (*a.rows)[0].Name; name != "Gala" {
				t.Errorf("the save stored %q", name)
			}
		})
	}
}
