package slicedriver

import (
	"testing"

	"github.com/iridiumgo/iridium/core/driver"
	"github.com/iridiumgo/iridium/core/driver/drivertest"
)

type trimChild struct {
	Name string
}

type trimModel struct {
	ID       uint
	Name     string
	Children []trimChild // large, often-unreferenced relationship
	Tags     []string
}

func (m trimModel) GetID() uint { return m.ID }

func cols(cs ...driver.IDriverColumn[trimModel]) []driver.IDriverColumn[trimModel] { return cs }

func TestNeededEncodeFields(t *testing.T) {
	got := neededEncodeFields[trimModel](cols(
		drivertest.Col[trimModel]("Name"),
		drivertest.Col[trimModel]("Address.City"),         // nested -> only "Address" preserved
		drivertest.RelCol[trimModel]("summary", "Orders"), // custom column w/ relationship
	))
	for _, want := range []string{"Name", "Address", "summary", "Orders", "ID"} {
		if _, ok := got[want]; !ok {
			t.Errorf("expected %q in needed set, got %v", want, got)
		}
	}
}

func TestTrimModelForEncode(t *testing.T) {
	t.Run("zeroes unreferenced slices, keeps referenced fields", func(t *testing.T) {
		m := &trimModel{
			ID:       7,
			Name:     "keep me",
			Children: make([]trimChild, 100000),
			Tags:     []string{"a", "b"},
		}
		needed := neededEncodeFields[trimModel](cols(drivertest.Col[trimModel]("Name")))
		trimmed := trimModelForEncode(m, needed)

		if trimmed.Name != "keep me" {
			t.Errorf("referenced field Name was lost: %q", trimmed.Name)
		}
		if trimmed.ID != 7 {
			t.Errorf("ID field should always be kept, got %d", trimmed.ID)
		}
		if trimmed.Children != nil {
			t.Errorf("unreferenced Children slice should be zeroed, got len %d", len(trimmed.Children))
		}
		if trimmed.Tags != nil {
			t.Errorf("unreferenced Tags slice should be zeroed, got %v", trimmed.Tags)
		}
		// The ORIGINAL must be untouched (trim works on a copy) so StateFn
		// callbacks that read the full model still see everything.
		if len(m.Children) != 100000 || len(m.Tags) != 2 {
			t.Errorf("original model was mutated: children=%d tags=%d", len(m.Children), len(m.Tags))
		}
	})

	t.Run("referenced slice is preserved", func(t *testing.T) {
		m := &trimModel{Tags: []string{"x", "y"}, Children: make([]trimChild, 5)}
		needed := neededEncodeFields[trimModel](cols(drivertest.Col[trimModel]("Tags")))
		trimmed := trimModelForEncode(m, needed)
		if len(trimmed.Tags) != 2 {
			t.Errorf("referenced Tags slice should be kept, got %v", trimmed.Tags)
		}
		if trimmed.Children != nil {
			t.Errorf("unreferenced Children should be zeroed")
		}
	})

	t.Run("empty needed set returns original (no-op)", func(t *testing.T) {
		m := &trimModel{Children: make([]trimChild, 3)}
		if got := trimModelForEncode(m, nil); got != m {
			t.Error("expected original pointer back for empty needed set")
		}
	})
}
