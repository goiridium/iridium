package modelcycle

import (
	"reflect"
	"strings"
	"testing"
	"time"
)

type category struct {
	ID       uint
	Name     string
	Parent   *category
	Children []*category
	AddedAt  time.Time
}

// nested holds its children by value, with no pointer anywhere.
type nested struct {
	Name     string
	Children []nested
}

type menu map[string]menu

type book struct {
	Title   string
	Reviews []review
}

type review struct {
	Text string
	Book *book
}

type shop struct {
	Name     string
	Shelves  map[string]review
	Featured *review
}

type quiet struct {
	Name   string
	Parent *quiet `form:"-"`
	links  *quiet
	Any    any
}

type links struct{ Parent *embedder }

type embedder struct {
	links
	Name string
}

type selfEmbedder struct {
	Name string
	*selfEmbedder
}

func TestPossible(t *testing.T) {
	for _, test := range []struct {
		value any
		want  bool
	}{
		{category{}, true},
		{&category{}, true},
		{nested{}, true},
		{menu{}, true},
		{book{}, true},
		{review{}, true},
		// It isn't part of a cycle itself, but leads to one.
		{shop{}, true},
		// The encoder writes the fields of an embedded struct, exported or not.
		{embedder{}, true},
		{quiet{}, false},
		{time.Time{}, false},
		{map[string][]string{}, false},
		{"text", false},
	} {
		typ := reflect.TypeOf(test.value)
		// Twice: worked out, then remembered.
		for range 2 {
			if got := Possible(typ); got != test.want {
				t.Errorf("Possible(%s) = %v, want %v", typ, got, test.want)
			}
		}
	}
}

func TestCheckLetsATreeThrough(t *testing.T) {
	root := &category{ID: 1, Name: "Root"}
	for i := range 5 {
		// The children know a parent that doesn't list them, as GORM loads one.
		root.Children = append(root.Children, &category{ID: uint(i + 2), Parent: &category{ID: 1, Name: "Root"}})
	}
	shared := &book{Title: "Shared"}
	// The rows of a tree in one array, the last one's children the first of them.
	array := []nested{{Name: "a"}, {Name: "b"}, {Name: "c"}}
	array[2].Children = array[:2]
	for name, value := range map[string]any{
		"a tree":               root,
		"slices of one array":  array,
		"a tree held by value": &nested{Name: "a", Children: []nested{{Name: "b", Children: []nested{{Name: "c"}}}, {Name: "d"}}},
		"two reviews of one book": &shop{
			Shelves: map[string]review{"new": {Book: shared}, "old": {Book: shared}}, Featured: &review{Book: shared},
		},
		"a parent the form leaves out": func() any { q := &quiet{}; q.Parent, q.links = q, q; return q }(),
		"nothing":                      (*category)(nil),
		"nil":                          nil,
	} {
		if err := Check(value); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestCheckFindsARecordThatHoldsItself(t *testing.T) {
	own := &category{Name: "its own parent"}
	own.Parent = own

	parent := &category{Name: "parent"}
	parent.Children = []*category{{Name: "first"}, {Name: "second", Parent: parent}}
	// A table's rows are copies of the driver's records.
	row := *parent

	rows := []nested{{Name: "a"}, {Name: "b"}}
	rows[1].Children = rows[:2]

	top := menu{}
	top["File"] = menu{"Recent": top}

	loved := &book{Title: "loved"}
	loved.Reviews = []review{{Text: "good", Book: loved}}

	self := &embedder{Name: "self"}
	self.Parent = self

	for name, test := range map[string]struct {
		value any
		says  string
	}{
		"its own parent":              {own, "category.Parent is category again"},
		"children that point back":    {parent, "category.Children[1].Parent is category again"},
		"a copy of such a record":     {&row, "category.Children[1].Parent.Children is category.Children again"},
		"rows held by value":          {&rows[1], "nested.Children[1].Children is nested.Children again"},
		"a map":                       {top, "menu[File][Recent] is menu again"},
		"a relation that points back": {loved, "book.Reviews[0].Book is book again"},
		"through an embedded struct":  {self, "embedder.links.Parent is embedder again"},
	} {
		err := Check(test.value)
		if err == nil || !strings.Contains(err.Error(), test.says) || !strings.Contains(err.Error(), `form:"-"`) {
			t.Errorf("%s: %v, want it to say %q and how to leave the field out", name, err, test.says)
		}
	}
}

// Records that share others make no cycle, but each is written wherever it is
// met: sixty that hold the next one twice are written 2^60 times.
func TestCheckFindsARecordThatHoldsTooMuch(t *testing.T) {
	shared := &category{Name: "last"}
	for range 60 {
		shared = &category{Parent: shared, Children: []*category{shared}}
	}
	chain := &category{Name: "last"}
	for range 1_000_000 {
		chain = &category{Parent: chain}
	}
	for name, value := range map[string]*category{"shared at every step": shared, "a million deep": chain} {
		started := time.Now()
		err := Check(value)
		if err == nil || !strings.Contains(err.Error(), "too many records") {
			t.Errorf("%s: %v, want it refused", name, err)
		}
		if took := time.Since(started); took > 5*time.Second {
			t.Errorf("%s took %s", name, took)
		}
	}
}

func TestEmbedsItself(t *testing.T) {
	if path, ok := EmbedsItself(reflect.TypeFor[selfEmbedder]()); !ok || path != "selfEmbedder.selfEmbedder" {
		t.Errorf("a type that embeds a pointer to itself: %q, %v", path, ok)
	}
	if path, ok := EmbedsItself(reflect.TypeFor[embedder]()); ok {
		t.Errorf("a named pointer in an embedded struct counts as embedding, at %s", path)
	}
}
