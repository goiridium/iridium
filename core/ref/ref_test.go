package ref_test

import (
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/goiridium/iridium/core/ref"
)

type base struct {
	ID        uint
	CreatedAt time.Time
}

type customer struct {
	Name    string
	Address address
}

type address struct {
	City string
}

type line struct {
	Name     string
	Quantity int
}

type node struct {
	Label  string
	Parent *node
}

type order struct {
	base
	Reference string
	Total     float64
	Customer  *customer
	Billing   customer
	Lines     []line
	Tree      node
	secret    string
}

func TestOfNamesFields(t *testing.T) {
	cases := []struct {
		got  string
		want string
	}{
		{ref.Of(func(o *order) *string { return &o.Reference }).String(), "Reference"},
		{ref.Of(func(o *order) *float64 { return &o.Total }).String(), "Total"},
		// A pointer to a struct is reached through: the probe allocates it.
		{ref.Of(func(o *order) *string { return &o.Customer.Name }).String(), "Customer.Name"},
		{ref.Of(func(o *order) *string { return &o.Customer.Address.City }).String(), "Customer.Address.City"},
		// The pointer itself, and what it points to, are both the field.
		{ref.Of(func(o *order) **customer { return &o.Customer }).String(), "Customer"},
		{ref.Of(func(o *order) *customer { return o.Customer }).String(), "Customer"},
		// A struct held by value shares its first field's address; the type
		// tells them apart.
		{ref.Of(func(o *order) *customer { return &o.Billing }).String(), "Billing"},
		{ref.Of(func(o *order) *string { return &o.Billing.Name }).String(), "Billing.Name"},
		// An embedded struct's fields are promoted, as forms and drivers name them.
		{ref.Of(func(o *order) *uint { return &o.ID }).String(), "ID"},
		{ref.Of(func(o *order) *time.Time { return &o.CreatedAt }).String(), "CreatedAt"},
		{ref.Of(func(o *order) *[]line { return &o.Lines }).String(), "Lines"},
		// A recursive type reaches one level of its own pointer.
		{ref.Of(func(o *order) *string { return &o.Tree.Parent.Label }).String(), "Tree.Parent.Label"},
		// A repeater's rows are named on the row's own type.
		{ref.Of(func(l *line) *int { return &l.Quantity }).String(), "Quantity"},
	}
	for _, c := range cases {
		if c.got != c.want {
			t.Errorf("got %q, want %q", c.got, c.want)
		}
	}
}

func TestOfRefusesWhatIsNotAField(t *testing.T) {
	cases := map[string]func(){
		"a slice's row": func() { ref.Of(func(o *order) *string { return &o.Lines[0].Name }) },
		"a local":       func() { ref.Of(func(o *order) *string { s := ""; return &s }) },
		"nil":           func() { ref.Of(func(o *order) *string { return nil }) },
		"the model":     func() { ref.Of(func(o *order) *order { return o }) },
		"unexported":    func() { ref.Of(func(o *order) *string { return &o.secret }) },
		"past the probe": func() {
			ref.Of(func(o *order) *string { return &o.Tree.Parent.Parent.Label })
		},
	}
	for name, fn := range cases {
		t.Run(name, func(t *testing.T) {
			defer func() {
				r := recover()
				if r == nil {
					t.Fatal("Of did not panic")
				}
				if !strings.Contains(r.(error).Error(), "ref.Of[ref_test.order]") {
					t.Errorf("panic %v does not name the model", r)
				}
			}()
			fn()
		})
	}
}

type stamps struct {
	ID    uint
	Place address
	Note  string
}

// shadowing has a field of its own for two of its embedded struct's names.
type shadowing struct {
	stamps
	ID    string
	Place string
}

type nested struct {
	Inner shadowing
}

// A field of an embedded struct that an outer field hides was named by the
// outer field's path: a ref to one field read and wrote another, typed as
// the one it didn't reach.
func TestOfRefusesAHiddenField(t *testing.T) {
	for want, got := range map[string]string{
		"ID":         ref.Of(func(s *shadowing) *string { return &s.ID }).String(),
		"Note":       ref.Of(func(s *shadowing) *string { return &s.Note }).String(),
		"Inner.ID":   ref.Of(func(n *nested) *string { return &n.Inner.ID }).String(),
		"Inner.Note": ref.Of(func(n *nested) *string { return &n.Inner.Note }).String(),
	} {
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
	for want, fn := range map[string]func() string{
		"stamps.ID":         func() string { return ref.Of(func(s *shadowing) *uint { return &s.stamps.ID }).String() },
		"stamps.Place.City": func() string { return ref.Of(func(s *shadowing) *string { return &s.stamps.Place.City }).String() },
		"Inner.stamps.ID":   func() string { return ref.Of(func(n *nested) *uint { return &n.Inner.stamps.ID }).String() },
	} {
		t.Run(want, func(t *testing.T) {
			defer func() {
				err, _ := recover().(error)
				if err == nil || !strings.Contains(err.Error(), "hides "+want) {
					t.Errorf("Of panicked with %v, want it to name %s", err, want)
				}
			}()
			t.Errorf("Of = %q, want a panic", fn())
		})
	}
}

// Eight models that all point at each other, as belongs-to relations do.
type (
	linkA struct {
		Name string
		links
	}
	linkB struct {
		Name string
		links
	}
	linkC struct {
		Name string
		links
	}
	linkD struct {
		Name string
		links
	}
	linkE struct {
		Name string
		links
	}
	linkF struct {
		Name string
		links
	}
	linkG struct {
		Name string
		links
	}
	linkH struct {
		Name string
		links
	}
	links struct {
		A *linkA
		B *linkB
		C *linkC
		D *linkD
		E *linkE
		F *linkF
		G *linkG
		H *linkH
	}
)

// The first ref on a model allocated every model reachable from it, by every
// way there is to reach it: half a second and over 100 MB at start-up for
// models as linked as these. A ref allocates as deep as it reaches.
func TestOfAllocatesOnlyAsDeepAsTheSelectorReaches(t *testing.T) {
	var before, after runtime.MemStats
	runtime.ReadMemStats(&before)
	for want, got := range map[string]string{
		"Name":       ref.Of(func(a *linkA) *string { return &a.Name }).String(),
		"B.Name":     ref.Of(func(a *linkA) *string { return &a.B.Name }).String(),
		"B.C.D.Name": ref.Of(func(a *linkA) *string { return &a.B.C.D.Name }).String(),
		"H.G":        ref.Of(func(a *linkA) **linkG { return &a.H.G }).String(),
	} {
		if got != want {
			t.Errorf("got %q, want %q", got, want)
		}
	}
	runtime.ReadMemStats(&after)
	if allocated := (after.TotalAlloc - before.TotalAlloc) >> 20; allocated > 8 {
		t.Errorf("four refs allocated %d MB", allocated)
	}
}

// Index took only a []E, so the rows of a []*Line, as gorm loads them, and of
// a named slice type couldn't be named.
func TestIndexNamesARowsField(t *testing.T) {
	type lineList []line
	type invoice struct {
		Values   []line
		Pointers []*line
		Named    lineList
	}
	quantity := ref.Of(func(l *line) *int { return &l.Quantity })
	var row ref.Ref[invoice, int] = ref.Index(ref.Of(func(i *invoice) *[]line { return &i.Values }), 2, quantity)
	if row != "Values[2].Quantity" {
		t.Errorf("Index = %q", row)
	}
	row = ref.Index(ref.Of(func(i *invoice) *[]*line { return &i.Pointers }), 0, quantity)
	if row != "Pointers[0].Quantity" {
		t.Errorf("Index = %q", row)
	}
	row = ref.Index(ref.Of(func(i *invoice) *lineList { return &i.Named }), 1, quantity)
	if row != "Named[1].Quantity" {
		t.Errorf("Index = %q", row)
	}
}

// A builder takes a Key, so a string literal, a string variable and a Ref
// are all its argument.
func name[K ref.Key](k K) string { return string(k) }

func TestKeyTakesStringsAndRefs(t *testing.T) {
	s := "Reference"
	if name("Reference") != name(s) || name(s) != name(ref.Of(func(o *order) *string { return &o.Reference })) {
		t.Error("a string and a Ref to the same field differ")
	}
}

func TestOfIsSafeConcurrently(t *testing.T) {
	type fresh struct{ A, B string }
	done := make(chan string)
	for range 8 {
		go func() { done <- ref.Of(func(f *fresh) *string { return &f.B }).String() }()
	}
	for range 8 {
		if got := <-done; got != "B" {
			t.Errorf("got %q", got)
		}
	}
}

// Addr infers the field's type from its address, so generated code names a
// field without spelling its type.
func TestAddrInfersTheFieldsType(t *testing.T) {
	o := ref.Probe[order]()
	var name ref.Ref[order, string] = ref.Addr(o, &o.Customer.Name)
	if name != "Customer.Name" {
		t.Errorf("Addr = %q", name)
	}
	if ref.Probe[order]() != o {
		t.Error("Probe returned another value")
	}
	defer func() {
		if recover() == nil {
			t.Error("Addr on a value that isn't the probe did not panic")
		}
	}()
	other := &order{}
	ref.Addr(other, &other.Reference)
}
