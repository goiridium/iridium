package form_test

import (
	"context"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"
	"uuid"

	"github.com/goiridium/iridium/core"
	"github.com/goiridium/iridium/core/form"
)

// sitePage is a model that leads back to itself in every way a model can.
type sitePage struct {
	ID       uint
	Title    string
	Parent   *sitePage
	First    *sitePage
	Last     *sitePage
	Children []*sitePage
	Sections []sitePage
	Related  map[string]*sitePage
	Labels   map[string]string
}

func (p sitePage) GetID() uint { return p.ID }

// wikiPage leads back to itself only through a struct it embeds, whose fields
// are form values though its name is unexported.
type wikiPage struct {
	wikiLinks
	Title  string
	Labels map[string]string
}

type wikiLinks struct {
	Next, Previous *wikiPage
	Editor         uuid.UUID
}

func (p wikiPage) GetID() string { return p.Title }

// A model that leads back to itself is written as form values and read back
// like any other, as far as the record goes.
func TestAModelThatLeadsBackToItselfAsFormValues(t *testing.T) {
	page := &sitePage{
		ID: 2, Title: "Prices",
		Parent:   &sitePage{ID: 1, Title: "Home", Labels: map[string]string{"menu": "top"}},
		Children: []*sitePage{{ID: 3, Title: "Yearly", First: &sitePage{ID: 5, Title: "Discounts"}}, {ID: 4, Title: "Monthly"}},
		Sections: []sitePage{{Title: "Taxes", Sections: []sitePage{{Title: "Quebec"}, {Title: "Ontario"}}}},
		Related:  map[string]*sitePage{"see also": {ID: 6, Title: "Contact"}},
	}
	values, err := form.ParseTypeToValues(context.Background(), page)
	if err != nil {
		t.Fatal(err)
	}
	for name, want := range map[string]string{
		"Title":                         "Prices",
		"Parent.Title":                  "Home",
		"Parent.Labels[menu]":           "top",
		"Children[0].First.Title":       "Discounts",
		"Children[1].Title":             "Monthly",
		"Sections[0].Sections[1].Title": "Ontario",
		"Related[see also].Title":       "Contact",
	} {
		if values.Get(name) != want {
			t.Errorf("%s is written as %q, want %q", name, values.Get(name), want)
		}
	}
	read, err := form.FormValuesToType[sitePage](context.Background(), values)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(read, page) {
		again, _ := form.ParseTypeToValues(context.Background(), read)
		t.Errorf("read back as %v, want %v", again, values)
	}
}

// Reading a model makes a value for each of its nil pointers to look for the
// fields the form values are for. In one that leads back to itself it went on
// along every pointer until the names were longer than the longest it was
// given, which a user makes as long as they like: minutes for a hundred
// letters.
func TestReadingAModelThatLeadsBackToItselfEnds(t *testing.T) {
	long := strings.Repeat("a", 5_000)
	page := readInTime[sitePage](t, url.Values{
		"Title":                    {"Prices"},
		"Parent.Title":             {"Home"},
		"Children[1].Title":        {"Monthly"},
		"Sections[0].Parent.Title": {"Taxes"},
		"Labels[" + long + "]":     {"b"},
	})
	if want := (&sitePage{
		Title: "Prices", Parent: &sitePage{Title: "Home"}, Children: []*sitePage{nil, {Title: "Monthly"}},
		Sections: []sitePage{{Parent: &sitePage{Title: "Taxes"}}}, Labels: map[string]string{long: "b"},
	}); !reflect.DeepEqual(page, want) {
		t.Errorf("read %+v, want %+v", page, want)
	}

	editor := uuid.New()
	wiki := readInTime[wikiPage](t, url.Values{
		"Title": {"Prices"}, "Next.Title": {"Orders"}, "Editor": {editor.String()}, "Labels[" + long + "]": {"b"},
	})
	if want := (&wikiPage{
		Title: "Prices", wikiLinks: wikiLinks{Next: &wikiPage{Title: "Orders"}, Editor: editor}, Labels: map[string]string{long: "b"},
	}); !reflect.DeepEqual(wiki, want) {
		t.Errorf("read %+v, want %+v", wiki, want)
	}
}

// A parent whose ID was left empty is no parent, as in a model that isn't a
// tree: an empty one would be saved as a record of its own.
func TestAnEmptyValueBeneathAPointerThatLeadsBackLeavesItNil(t *testing.T) {
	page := readInTime[sitePage](t, url.Values{"Title": {"Prices"}, "Parent.ID": {""}})
	if want := (&sitePage{Title: "Prices"}); !reflect.DeepEqual(page, want) {
		t.Errorf("read %+v, want %+v", page, want)
	}
}

func readInTime[T core.Model](t *testing.T, values url.Values) *T {
	t.Helper()
	done := make(chan *T)
	go func() {
		read, err := form.FormValuesToType[T](context.Background(), values)
		if err != nil {
			t.Error(err)
		}
		done <- read
	}()
	select {
	case read := <-done:
		return read
	case <-time.After(20 * time.Second):
		t.Fatalf("the form values are still being read into a %T after 20 seconds", *new(T))
		return nil
	}
}

// A record that holds itself has no end of form values.
func TestARecordThatHoldsItselfIsNoFormValues(t *testing.T) {
	page := &sitePage{ID: 1, Title: "Home"}
	page.Children = []*sitePage{{ID: 2, Title: "Prices", Parent: page}}
	_, err := form.ParseTypeToValues(context.Background(), page)
	if err == nil || !strings.Contains(err.Error(), "sitePage holds itself: sitePage.Children[0].Parent is sitePage again") {
		t.Fatalf("%v, want an error that says where the page holds itself", err)
	}
}
