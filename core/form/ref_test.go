package form_test

import (
	"errors"
	"fmt"
	"net/http/httptest"
	"net/url"
	"reflect"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/goiridium/iridium/bootstrap/batch"
	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/context/ctxrules"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/enum"
	"github.com/goiridium/iridium/core/field"
	"github.com/goiridium/iridium/core/field/display"
	"github.com/goiridium/iridium/core/field/fields"
	"github.com/goiridium/iridium/core/field/layout"
	"github.com/goiridium/iridium/core/field/layout/repeater"
	"github.com/goiridium/iridium/core/form"
	"github.com/goiridium/iridium/core/form/options"
	"github.com/goiridium/iridium/core/ref"
	"github.com/goiridium/iridium/core/types"
)

type refStatus string

type refLine struct {
	Name string
	Qty  int
}

type refOrder struct {
	ID       uint
	Customer string
	Age      int
	Status   refStatus
	Trigger  string
	Lines    []refLine
}

func (o refOrder) GetID() uint { return o.ID }

// The refs a form over refOrder names its fields with: the order's own, and
// those of a line, which a repeater's row fields are named relative to.
var (
	refCustomer = ref.Of(func(o *refOrder) *string { return &o.Customer })
	refAge      = ref.Of(func(o *refOrder) *int { return &o.Age })
	refStatusOf = ref.Of(func(o *refOrder) *refStatus { return &o.Status })
	refTrigger  = ref.Of(func(o *refOrder) *string { return &o.Trigger })
	refLines    = ref.Of(func(o *refOrder) *[]refLine { return &o.Lines })
	refLineName = ref.Of(func(l *refLine) *string { return &l.Name })
	refLineQty  = ref.Of(func(l *refLine) *int { return &l.Qty })
)

// refForm is a form named only with refs, its fields each in a layout, so a
// field's form path ("../Who/Age") differs from its data path ("Age").
func refForm(store *slicedriver.SliceDriver[refOrder], trigger func(ctx *ctxform.Field[refOrder]), row func(ctx *ctxform.Field[refOrder])) *form.FormDefinitionResolvable[refOrder] {
	return form.New[refOrder](store).
		Schema(
			layout.NewFieldSet[refOrder]("Who").Schema(
				fields.NewInput[refOrder](refCustomer),
				fields.NewInput[refOrder](refAge).Integer(),
				fields.NewInput[refOrder](refStatusOf),
			),
			repeater.NewRepeater[refOrder](refLines).Schema(
				layout.NewGrid[refOrder]("Line").Schema(
					fields.NewInput[refOrder](refLineName),
					fields.NewInput[refOrder](refLineQty).Integer().Live().
						AfterStateUpdated(func(state string, ctx *ctxform.Field[refOrder]) (string, error) {
							row(ctx)
							return state, nil
						}),
				),
			),
			layout.NewFieldSet[refOrder]("Actions").Schema(
				fields.NewInput[refOrder](refTrigger).Live().
					AfterStateUpdated(func(state string, ctx *ctxform.Field[refOrder]) (string, error) {
						trigger(ctx)
						return state, nil
					}),
			),
		)
}

func refData() url.Values {
	return url.Values{
		"Customer":      {"Ada"},
		"Age":           {"36"},
		"Status":        {"open"},
		"Lines[0].Name": {"Bolt"},
		"Lines[0].Qty":  {"4"},
		"Lines[1].Name": {"Nut"},
		"Lines[1].Qty":  {"9"},
		"Trigger":       {"go"},
	}
}

func runRefLive(t *testing.T, target string, trigger func(ctx *ctxform.Field[refOrder]), row func(ctx *ctxform.Field[refOrder])) {
	t.Helper()
	batch.RegisterUserType[refOrder]()
	rows := []refOrder{}
	store := slicedriver.New(&rows, nil)
	ctx := ctxform.NewFormSubmitContext[refOrder](
		httptest.NewRequest("GET", "/", nil), httptest.NewRecorder(),
		&refOrder{}, enum.FormOperationCreate, store,
	)
	ran := map[string]bool{}
	definition := refForm(store,
		func(ctx *ctxform.Field[refOrder]) { ran["Trigger"] = true; trigger(ctx) },
		func(ctx *ctxform.Field[refOrder]) { ran["row"] = true; row(ctx) },
	)
	manager := newLifecycleManager[refOrder](definition.Resolve(ctx), refData(), ctx, options.NewIgnoreAllFieldValidation())
	if _, err := manager.RunLiveLifecycle(target); err != nil {
		t.Fatal(err)
	}
	if want := map[bool]string{true: "Trigger", false: "row"}[target == "Trigger"]; !ran[want] {
		t.Fatalf("the %s callback didn't run for a change to %s", want, target)
	}
}

// readBack reads the field at dataPath as it stands after a Set.
func readBack(ctx *ctxform.Field[refOrder], dataPath string) string {
	path, err := ctx.PathOf(dataPath)
	if err != nil {
		return err.Error()
	}
	value, err := ctx.Raw().GetAs[string](path)
	if err != nil {
		return err.Error()
	}
	return value
}

// A ref names a field wherever its layouts put it, and reads and writes it
// as the field's own Go type: an int, and a named string type, with no type
// argument to keep in step with the model.
func TestGetAndSetUseTheFieldsOwnType(t *testing.T) {
	var failure error
	fail := func(err error) { failure = errors.Join(failure, err) }
	runRefLive(t, "Trigger", func(ctx *ctxform.Field[refOrder]) {
		customer, err := ctx.Get(refCustomer)
		if err != nil || customer != "Ada" {
			fail(fmt.Errorf("Get(Customer) = %q, %v", customer, err))
		}
		var age int // Get's result is the field's type: this assignment compiles
		age, err = ctx.Get(refAge)
		if err != nil || age != 36 {
			fail(fmt.Errorf("Get(Age) = %d, %v", age, err))
		}
		var status refStatus
		status, err = ctx.Get(refStatusOf)
		if err != nil || status != "open" {
			fail(fmt.Errorf("Get(Status) = %q, %v", status, err))
		}
		// A row's field from the root takes the row: Index builds its data path.
		qty, err := ctx.Get(ref.Index(refLines, 1, refLineQty))
		if err != nil || qty != 9 {
			fail(fmt.Errorf("Get(Lines[1].Qty) = %d, %v", qty, err))
		}
		if err := ctx.Set(refAge, 40); err != nil {
			fail(err)
		}
		if err := ctx.Set(refStatusOf, refStatus("closed")); err != nil {
			fail(err)
		}
		if err := ctx.Set(ref.Index(refLines, 0, refLineName), "Screw"); err != nil {
			fail(err)
		}
		for path, want := range map[string]string{"Age": "40", "Status": "closed", "Lines[0].Name": "Screw", "Lines[1].Name": "Nut"} {
			if got := readBack(ctx, path); got != want {
				fail(fmt.Errorf("%s = %q after Set, want %q", path, got, want))
			}
		}
	}, func(*ctxform.Field[refOrder]) {})
	if failure != nil {
		t.Fatal(failure)
	}
}

// A ref on a repeater's row type names a field of the row the asking field
// sits in, as the row's fields are named in its Schema.
func TestGetARowsRefReadsTheAskingFieldsRow(t *testing.T) {
	var failure error
	fail := func(err error) { failure = errors.Join(failure, err) }
	runRefLive(t, "Lines[1].Qty", func(*ctxform.Field[refOrder]) {}, func(ctx *ctxform.Field[refOrder]) {
		name, err := ctx.Get(refLineName)
		if err != nil || name != "Nut" {
			fail(fmt.Errorf("Get(Name) from row 1 = %q, %v", name, err))
		}
		// The order's own refs still reach the root from inside a row.
		if customer, err := ctx.Get(refCustomer); err != nil || customer != "Ada" {
			fail(fmt.Errorf("Get(Customer) from a row = %q, %v", customer, err))
		}
		if err := ctx.Set(refLineName, "Washer"); err != nil {
			fail(err)
		}
		if got := readBack(ctx, "Lines[1].Name"); got != "Washer" {
			fail(fmt.Errorf("Lines[1].Name = %q, want Washer", got))
		}
		if got := readBack(ctx, "Lines[0].Name"); got != "Bolt" {
			fail(fmt.Errorf("Lines[0].Name = %q, want Bolt: Set reached another row", got))
		}
	})
	if failure != nil {
		t.Fatal(failure)
	}
}

// A ref on a row type from a field in no row, or on a type that is neither
// the form's model nor the asking field's row, is an error, not a read of
// some other field.
func TestGetRefusesARefFromTheWrongPlace(t *testing.T) {
	type stranger struct{ Name string }
	strangerName := ref.Of(func(s *stranger) *string { return &s.Name })
	var failure error
	runRefLive(t, "Trigger", func(ctx *ctxform.Field[refOrder]) {
		if got, err := ctx.Get(refLineName); err == nil {
			failure = errors.Join(failure, fmt.Errorf("a row ref from outside a row read %q", got))
		}
	}, func(*ctxform.Field[refOrder]) {})
	runRefLive(t, "Lines[0].Qty", func(*ctxform.Field[refOrder]) {}, func(ctx *ctxform.Field[refOrder]) {
		if got, err := ctx.Get(strangerName); err == nil {
			failure = errors.Join(failure, fmt.Errorf("a ref on another type read %q", got))
		}
	})
	if failure != nil {
		t.Fatal(failure)
	}
}

// A form named with refs saves as one named with strings: the repeater's
// rows and the enum land in the model.
func TestFormNamedWithRefsSaves(t *testing.T) {
	batch.RegisterUserType[refOrder]()
	rows := []refOrder{}
	store := slicedriver.New(&rows, nil)
	var saved *refOrder
	definition := refForm(store, func(*ctxform.Field[refOrder]) {}, func(*ctxform.Field[refOrder]) {}).
		Action(func(ctx *ctxform.FormSubmit[refOrder]) error {
			model, err := ctx.FormModel()
			saved = model
			return err
		})
	ctx := ctxform.NewFormSubmitContext[refOrder](
		httptest.NewRequest("POST", "/", nil), httptest.NewRecorder(),
		&refOrder{}, enum.FormOperationCreate, store,
	)
	manager := newLifecycleManager[refOrder](definition.Resolve(ctx), refData(), ctx, options.NewIncludeAllFieldValidation())
	if _, err := manager.RunActionLifecycle(); err != nil {
		t.Fatal(err)
	}
	want := refOrder{Customer: "Ada", Age: 36, Status: "open", Trigger: "go", Lines: []refLine{{"Bolt", 4}, {"Nut", 9}}}
	if saved == nil || !reflect.DeepEqual(*saved, want) {
		t.Fatalf("saved %+v, want %+v", saved, want)
	}
}

// Get and Set take a ref, GetAs and SetAs a form path, and PathOf and
// FieldLabel either: a ref is found wherever the layouts put its field, a form
// path is relative to the asking field's layout, and both name the same
// field.
func TestAccessorsTakeRefsAndFormPaths(t *testing.T) {
	var failure error
	fail := func(err error) { failure = errors.Join(failure, err) }
	runRefLive(t, "Trigger", func(ctx *ctxform.Field[refOrder]) {
		if got, err := ctx.Get(refCustomer); err != nil || got != "Ada" {
			fail(fmt.Errorf("Get(refCustomer) = %q, %v", got, err))
		}
		// A form path starts from the Actions fieldset; it is not a data path.
		if got, err := ctx.GetAs[string]("../Who/Customer"); err != nil || got != "Ada" {
			fail(fmt.Errorf(`GetAs("../Who/Customer") = %q, %v`, got, err))
		}
		if got, err := ctx.GetAs[int]("../Who/Age"); err != nil || got != 36 {
			fail(fmt.Errorf(`GetAs[int]("../Who/Age") = %d, %v`, got, err))
		}
		if got, err := ctx.Get(ref.As[string](refAge)); err != nil || got != "36" {
			fail(fmt.Errorf("Get(refAge as a string) = %q, %v", got, err))
		}
		byRef, err := ctx.PathOf(refAge)
		byData, err2 := ctx.PathOf("Age")
		if err != nil || err2 != nil || byRef != byData || byRef != "../Who/Age" {
			fail(fmt.Errorf("PathOf(refAge) = %q, %v; PathOf(\"Age\") = %q, %v", byRef, err, byData, err2))
		}
		if label, ok := ctx.FieldLabel(refAge); !ok || label == "" {
			fail(fmt.Errorf("FieldLabel(refAge) = %q, %v", label, ok))
		}
		if err := ctx.Set(refAge, 41); err != nil {
			fail(err)
		}
		if got := readBack(ctx, "Age"); got != "41" {
			fail(fmt.Errorf("Age = %q after Set(refAge, 41)", got))
		}
		who := "../Who/"
		if err := errors.Join(ctx.SetAs(who+"Age", 42), ctx.SetAs(who+"Status", refStatus("held"))); err != nil {
			fail(err)
		}
		if age, status := readBack(ctx, "Age"), readBack(ctx, "Status"); age != "42" || status != "held" {
			fail(fmt.Errorf("Age, Status = %q, %q after SetAs", age, status))
		}
		// A rule's helpers take the field's context through Rule.
		path, err := ctxrules.PathOf(ctx.Rule(), "Lines[0].Qty")
		if err != nil {
			fail(err)
		} else if got, err := ctxrules.Value(ctx.Rule(), path, reflect.TypeFor[int]()); err != nil || got != 4 {
			fail(fmt.Errorf("ctxrules.Value(Lines[0].Qty) = %v, %v", got, err))
		}
		if back, ok := ctxform.FieldFrom[refOrder](ctx.Rule()); !ok || back != ctx {
			fail(errors.New("FieldFrom didn't give back the field the rule's context was made from"))
		}
		if _, ok := ctxform.FieldFrom[refLine](ctx.Rule()); ok {
			fail(errors.New("FieldFrom gave a field of a form over another model"))
		}
	}, func(*ctxform.Field[refOrder]) {})
	runRefLive(t, "Lines[1].Qty", func(*ctxform.Field[refOrder]) {}, func(ctx *ctxform.Field[refOrder]) {
		if got, err := ctx.Get(refLineName); err != nil || got != "Nut" {
			fail(fmt.Errorf("Get(refLineName) from row 1 = %q, %v", got, err))
		}
		if got, err := ctx.GetAs[string]("Name"); err != nil || got != "Nut" {
			fail(fmt.Errorf(`GetAs("Name") from row 1 = %q, %v`, got, err))
		}
		if err := ctx.Set(refLineName, "Washer"); err != nil {
			fail(err)
		}
		if got := readBack(ctx, "Lines[1].Name"); got != "Washer" {
			fail(fmt.Errorf("Lines[1].Name = %q after Set(refLineName)", got))
		}
		if got := readBack(ctx, "Lines[0].Name"); got != "Bolt" {
			fail(fmt.Errorf("Lines[0].Name = %q: Set(refLineName) reached another row", got))
		}
	})
	if failure != nil {
		t.Fatal(failure)
	}
}

// mustPanic runs build and returns what it panicked with, failing the test
// when it didn't panic.
func mustPanic(t *testing.T, build func()) (message string) {
	t.Helper()
	defer func() {
		r := recover()
		if r == nil {
			t.Error("the form was built")
		}
		message = fmt.Sprint(r)
	}()
	build()
	return ""
}

// A ref on a repeater's row type given to a field outside its rows named
// whichever field of the form's model had the same name, so a line's Name
// saved into the order's. Schema refuses it, and a ref on the form's model
// in a repeater's rows, or on another model.
func TestSchemaRefusesARefOnATypeTheFieldDoesntSitIn(t *testing.T) {
	type stranger struct{ Customer string }
	strangers := ref.Of(func(s *stranger) *string { return &s.Customer })
	input := func(name ref.Ref[refLine, string]) *fields.InputResolvable[refOrder] {
		return fields.NewInput[refOrder](name)
	}
	for name, c := range map[string]struct {
		schema func() field.IFormFieldResolvable[refOrder]
		want   []string
	}{
		"a row's ref at the root": {
			func() field.IFormFieldResolvable[refOrder] { return input(refLineName) },
			[]string{`"Name"`, "form_test.refLine", "form_test.refOrder"},
		},
		"a row's ref in a layout": {
			func() field.IFormFieldResolvable[refOrder] {
				return layout.NewFieldSet[refOrder]("Who").Schema(layout.NewGrid[refOrder]("Grid").Schema(input(refLineName)))
			},
			[]string{`"Name"`, "form_test.refLine", "form_test.refOrder"},
		},
		"a row's ref in a display field": {
			func() field.IFormFieldResolvable[refOrder] { return display.NewText[refOrder](refLineName) },
			[]string{`"Name"`, "form_test.refLine", "form_test.refOrder"},
		},
		"the model's ref in a row": {
			func() field.IFormFieldResolvable[refOrder] {
				return repeater.NewRepeater[refOrder](refLines).Schema(fields.NewInput[refOrder](refCustomer))
			},
			[]string{`"Customer"`, "form_test.refOrder", "form_test.refLine"},
		},
		"the model's ref in a row of a repeater named by a string": {
			func() field.IFormFieldResolvable[refOrder] {
				return repeater.NewRepeater[refOrder]("Lines").Schema(layout.NewGrid[refOrder]("Line").Schema(fields.NewInput[refOrder](refCustomer)))
			},
			[]string{`"Customer"`, "form_test.refOrder", "form_test.refLine"},
		},
		"another model's ref": {
			func() field.IFormFieldResolvable[refOrder] { return fields.NewInput[refOrder](strangers) },
			[]string{`"Customer"`, "form_test.stranger", "form_test.refOrder"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			message := mustPanic(t, func() { form.New[refOrder](nil).Schema(c.schema()) })
			for _, want := range c.want {
				if !strings.Contains(message, want) {
					t.Errorf("Schema panicked with %q, want it to name %s", message, want)
				}
			}
		})
	}
}

// A repeater with no model field of its name is one the app fills itself:
// its rows' type isn't known, so refs on any type name its fields.
func TestSchemaTakesAnyRefInRowsOfNoModelField(t *testing.T) {
	form.New[refOrder](nil).Schema(
		repeater.NewRepeater[refOrder]("Extras").Schema(fields.NewInput[refOrder](refLineName)),
	)
}

// Fields with a form tag //

type refTaggedLine struct {
	SKU string `form:"sku_code"`
	Qty int    `form:"qty"`
}

type refOwner struct{ Email string }

type refAccount struct {
	ID    uint
	Email string          `form:"email_address"`
	Lines []refTaggedLine `form:"tagged_lines"`
	Owner *refOwner       `form:"owned_by"`
}

func (a refAccount) GetID() uint { return a.ID }

// A form names a field by its form tag and a ref holds Go field names, so a
// field built with a ref to a tagged one was a field of its own: it showed
// nothing and saved nothing. A ref names the tagged field, in a repeater's
// rows, and in Get, Set and PathOf too.
func TestARefNamesAFieldWithAFormTag(t *testing.T) {
	batch.RegisterUserType[refAccount]()
	email := ref.Of(func(a *refAccount) *string { return &a.Email })
	lines := ref.Of(func(a *refAccount) *[]refTaggedLine { return &a.Lines })
	sku := ref.Of(func(l *refTaggedLine) *string { return &l.SKU })
	qty := ref.Of(func(l *refTaggedLine) *int { return &l.Qty })

	var ran bool
	store := slicedriver.New(&[]refAccount{}, nil)
	definition := form.New[refAccount](store).Schema(
		fields.NewInput[refAccount](email),
		repeater.NewRepeater[refAccount](lines).Schema(
			fields.NewInput[refAccount](sku),
			fields.NewInput[refAccount](qty).Integer().Live().
				AfterStateUpdated(func(state string, ctx *ctxform.Field[refAccount]) (string, error) {
					ran = true
					if got, err := ctx.Get(email); err != nil || got != "ada@example.com" {
						t.Errorf("Get(Email) = %q, %v", got, err)
					}
					if got, err := ctx.Get(sku); err != nil || got != "B-2" {
						t.Errorf("Get(SKU) = %q, %v, want the row's", got, err)
					}
					if got, err := ctx.Get(ref.Index(lines, 0, sku)); err != nil || got != "A-1" {
						t.Errorf("Get(Lines[0].SKU) = %q, %v", got, err)
					}
					if path, err := ctx.PathOf(email); err != nil || path != "../../email_address" {
						t.Errorf("PathOf(Email) = %q, %v", path, err)
					}
					if err := ctx.Set(sku, "B-3"); err != nil {
						t.Errorf("Set(SKU) = %v", err)
					}
					return state, nil
				}),
		),
	)
	data := url.Values{
		"email_address":            {"ada@example.com"},
		"tagged_lines[0].sku_code": {"A-1"}, "tagged_lines[0].qty": {"4"},
		"tagged_lines[1].sku_code": {"B-2"}, "tagged_lines[1].qty": {"9"},
	}
	ctx := ctxform.NewFormSubmitContext[refAccount](
		httptest.NewRequest("GET", "/", nil), httptest.NewRecorder(),
		&refAccount{}, enum.FormOperationCreate, store,
	)
	manager := newLifecycleManager[refAccount](definition.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
	if _, err := manager.RunLiveLifecycle("tagged_lines[1].qty"); err != nil {
		t.Fatal(err)
	}
	if !ran {
		t.Fatal("the row's callback didn't run")
	}

	var saved *refAccount
	definition.Action(func(ctx *ctxform.FormSubmit[refAccount]) error {
		model, err := ctx.FormModel()
		saved = model
		return err
	})
	ctx = ctxform.NewFormSubmitContext[refAccount](
		httptest.NewRequest("POST", "/", nil), httptest.NewRecorder(),
		&refAccount{}, enum.FormOperationCreate, store,
	)
	manager = newLifecycleManager[refAccount](definition.Resolve(ctx), data, ctx, options.NewIncludeAllFieldValidation())
	if _, err := manager.RunActionLifecycle(); err != nil {
		t.Fatal(err)
	}
	want := refAccount{Email: "ada@example.com", Lines: []refTaggedLine{{"A-1", 4}, {"B-2", 9}}}
	if saved == nil || !reflect.DeepEqual(*saved, want) {
		t.Errorf("saved %+v, want %+v", saved, want)
	}
}

// A driver loads relationships by their Go names, not by their form tags.
func TestARefToATaggedRelationshipLoadsItByItsGoName(t *testing.T) {
	definition := form.New[refAccount](nil).Schema(
		fields.NewInput[refAccount](ref.Of(func(a *refAccount) *string { return &a.Owner.Email })),
		repeater.NewRepeater[refAccount](ref.Of(func(a *refAccount) *[]refTaggedLine { return &a.Lines })).Schema(
			fields.NewInput[refAccount](ref.Of(func(l *refTaggedLine) *string { return &l.SKU })),
		),
	)
	if want := map[string]any{"Owner": nil, "Lines": nil}; !reflect.DeepEqual(definition.FieldRelationships, want) {
		t.Errorf("relationships = %v, want %v", definition.FieldRelationships, want)
	}
}

// Kinds of value //

// refMood has a String method that isn't its value, as an enum's label is.
type refMood string

func (m refMood) String() string { return "label of " + string(m) }

type refTags []string

type refKinds struct {
	ID      uint
	Moods   []refMood
	Mood    *refMood
	Tags    refTags
	Starts  time.Time
	Meta    map[string]string
	Name    string
	Guests  int
	Trigger string
}

func (k refKinds) GetID() uint { return k.ID }

var (
	kindMoods   = ref.Of(func(k *refKinds) *[]refMood { return &k.Moods })
	kindMood    = ref.Of(func(k *refKinds) **refMood { return &k.Mood })
	kindTags    = ref.Of(func(k *refKinds) *refTags { return &k.Tags })
	kindStarts  = ref.Of(func(k *refKinds) *time.Time { return &k.Starts })
	kindMeta    = ref.Of(func(k *refKinds) *map[string]string { return &k.Meta })
	kindName    = ref.Of(func(k *refKinds) *string { return &k.Name })
	kindGuests  = ref.Of(func(k *refKinds) *int { return &k.Guests })
	kindTrigger = ref.Of(func(k *refKinds) *string { return &k.Trigger })
)

// runKinds runs check from a live callback of a form over refKinds.
func runKinds(t *testing.T, check func(t *testing.T, ctx *ctxform.Field[refKinds])) {
	t.Helper()
	batch.RegisterUserType[refKinds]()
	rows := []refKinds{}
	store := slicedriver.New(&rows, nil)
	moods := map[string]string{"open": "Open", "shut": "Shut"}
	ran := false
	definition := form.New[refKinds](store).Schema(
		layout.NewFieldSet[refKinds]("Kinds").Schema(
			fields.NewSelect[refKinds](kindMoods).Multiple().OptionsUnordered(moods),
			fields.NewSelect[refKinds](kindMood).OptionsUnordered(moods),
			fields.NewSelect[refKinds](kindTags).Multiple().OptionsUnordered(map[string]string{"a": "A", "b": "B"}),
			fields.NewTime[refKinds](kindStarts).ShowTime().Timezone("America/Toronto"),
			fields.NewInput[refKinds](kindMeta),
			fields.NewInput[refKinds](kindName),
			fields.NewInput[refKinds](kindGuests).Integer(),
		),
		fields.NewInput[refKinds](kindTrigger).Live().
			AfterStateUpdated(func(state string, ctx *ctxform.Field[refKinds]) (string, error) {
				ran = true
				check(t, ctx)
				return state, nil
			}),
	)
	ctx := ctxform.NewFormSubmitContext[refKinds](
		httptest.NewRequest("GET", "/", nil), httptest.NewRecorder(),
		&refKinds{}, enum.FormOperationCreate, store,
	)
	data := url.Values{
		"Moods": {"open", "shut"}, "Mood": {"open"}, "Tags": {"a", "b"},
		"Starts": {"2026-01-15T10:30:00.000"}, "Trigger": {"go"},
	}
	manager := newLifecycleManager[refKinds](definition.Resolve(ctx), data, ctx, options.NewIgnoreAllFieldValidation())
	if _, err := manager.RunLiveLifecycle("Trigger"); err != nil {
		t.Fatal(err)
	}
	if !ran {
		t.Fatal("Trigger's AfterStateUpdated didn't run")
	}
}

// rawText reads the state of the field key names, as the browser holds it.
func rawText[V any](t *testing.T, ctx *ctxform.Field[refKinds], key ref.Ref[refKinds, V]) []string {
	t.Helper()
	text, err := ctx.Raw().Get(ref.As[[]string](key))
	if err != nil {
		t.Fatal(err)
	}
	return text
}

// A slice of a named type and a pointer to one had no value: reading them
// failed at run time, and writing them stored what their String method
// says, a label no option has.
func TestGetAndSetNamedTypesInSlicesAndPointers(t *testing.T) {
	runKinds(t, func(t *testing.T, ctx *ctxform.Field[refKinds]) {
		if moods, err := ctx.Get(kindMoods); err != nil || !slices.Equal(moods, []refMood{"open", "shut"}) {
			t.Errorf("Get([]refMood) = %v, %v", moods, err)
		}
		if mood, err := ctx.Get(kindMood); err != nil || mood == nil || *mood != "open" {
			t.Errorf("Get(*refMood) = %v, %v", mood, err)
		}
		if tags, err := ctx.Get(kindTags); err != nil || !slices.Equal(tags, refTags{"a", "b"}) {
			t.Errorf("Get(refTags) = %v, %v", tags, err)
		}

		if err := ctx.Set(kindMoods, []refMood{"shut"}); err != nil {
			t.Error(err)
		}
		if got := rawText(t, ctx, kindMoods); !slices.Equal(got, []string{"shut"}) {
			t.Errorf("Moods holds %q after Set, want its value", got)
		}
		shut := refMood("shut")
		if err := ctx.Set(kindMood, &shut); err != nil {
			t.Error(err)
		}
		if got := rawText(t, ctx, kindMood); !slices.Equal(got, []string{"shut"}) {
			t.Errorf("Mood holds %q after Set, want its value", got)
		}
		if err := ctx.Set(kindMood, nil); err != nil {
			t.Error(err)
		}
		if mood, err := ctx.Raw().Get(kindMood); err != nil || mood != nil {
			t.Errorf("Get(*refMood) = %v, %v after Set(nil)", mood, err)
		}
		if err := ctx.Set(kindMoods, nil); err != nil {
			t.Error(err)
		}
		if moods, err := ctx.Raw().Get(kindMoods); err != nil || len(moods) != 0 {
			t.Errorf("Get([]refMood) = %v, %v after Set(nil)", moods, err)
		}
	})
}

// Set wrote a value of a type no field's state has, a map say, as Go prints
// it. It is refused, the field left as it was, and the error says how to
// name the field by its text.
func TestSetAndGetRefuseATypeWithoutATextForm(t *testing.T) {
	runKinds(t, func(t *testing.T, ctx *ctxform.Field[refKinds]) {
		if err := ctx.Set(ref.As[string](kindMeta), "k=v"); err != nil {
			t.Error(err)
		}
		if err := ctx.Set(kindMeta, map[string]string{"a": "b"}); !errors.Is(err, types.ErrNotValueType) || !strings.Contains(err.Error(), "ref.As[string]") {
			t.Errorf("Set(map) = %v, want ErrNotValueType naming ref.As", err)
		}
		if _, err := ctx.Raw().Get(kindMeta); !errors.Is(err, types.ErrNotValueType) || !strings.Contains(err.Error(), "ref.As[string]") {
			t.Errorf("Get(map) = %v, want ErrNotValueType naming ref.As", err)
		}
		if _, err := ctx.Raw().GetAs[map[string]string]("../Kinds/Meta"); !errors.Is(err, types.ErrNotValueType) || !strings.Contains(err.Error(), "GetAs[string]") {
			t.Errorf("GetAs of a map = %v, want an error that says to read its text", err)
		}
		if text, err := ctx.Raw().Get(ref.As[string](kindMeta)); err != nil || text != "k=v" {
			t.Errorf("Meta holds %q, %v after a refused Set", text, err)
		}
	})
}

// A read without validation lost the field's zone: a time field's 10:30 in
// Toronto was read as 10:30 UTC, five hours early.
func TestRawReadsATimeInItsFieldsZone(t *testing.T) {
	toronto, err := time.LoadLocation("America/Toronto")
	if err != nil {
		t.Fatal(err)
	}
	want := time.Date(2026, 1, 15, 10, 30, 0, 0, toronto)
	runKinds(t, func(t *testing.T, ctx *ctxform.Field[refKinds]) {
		validated, err := ctx.Get(kindStarts)
		if err != nil || !validated.Equal(want) {
			t.Errorf("Get(Starts) = %v, %v, want %v", validated, err, want)
		}
		raw, err := ctx.Raw().Get(kindStarts)
		if err != nil || !raw.Equal(want) {
			t.Errorf("Raw().Get(Starts) = %v, %v, want %v", raw, err, want)
		}
	})
}

// An empty field is its type's zero value, not an error, and a pointer tells
// it from a zero.
func TestGetAnEmptyFieldIsItsZeroValue(t *testing.T) {
	runKinds(t, func(t *testing.T, ctx *ctxform.Field[refKinds]) {
		if name, err := ctx.Get(kindName); err != nil || name != "" {
			t.Errorf("Get(Name) = %q, %v", name, err)
		}
		if guests, err := ctx.Get(kindGuests); err != nil || guests != 0 {
			t.Errorf("Get(Guests) = %d, %v", guests, err)
		}
		if guests, err := ctx.Get(ref.As[*int](kindGuests)); err != nil || guests != nil {
			t.Errorf("Get(Guests as a *int) = %v, %v", guests, err)
		}
		if err := ctx.Set(kindGuests, 0); err != nil {
			t.Error(err)
		}
		if guests, err := ctx.Get(ref.As[*int](kindGuests)); err != nil || guests == nil || *guests != 0 {
			t.Errorf("Get(Guests as a *int) = %v, %v after Set(0)", guests, err)
		}
	})
}
