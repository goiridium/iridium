package form_test

import (
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/core/driver/slicedriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/layout"
	"github.com/iridiumgo/iridium/core/form"
)

var nodeDriver *slicedriver.SliceDriver[TestForm]

func TestPopulate(t *testing.T) {
	batch.RegisterUserType[TestForm]()

	t.Run("test form tree population", func(t *testing.T) {
		f := form.NewForm[TestForm](nodeDriver).
			Schema(
				components.NewInputResolvable[TestForm, string]("joe"),
				components.NewInputResolvable[TestForm, string]("mary"),
				layout.NewGridResolvable[TestForm]("grid").
					Schema(
						components.NewInputResolvable[TestForm, string]("barry"),
						components.NewSelectResolvable[TestForm, string]("jerry"),
						layout.NewGridResolvable[TestForm]("nested-grid").
							Schema(
								components.NewInputResolvable[TestForm, string]("gerry"),
							),
					),
				layout.NewCardResolvable[TestForm]("card").
					Schema(
						components.NewInputResolvable[TestForm, string]("larry"),
					),
			)

		ctx := basicEmptyCtx()
		root := form.NewFormTree[TestForm](f.Resolve(ctx).FieldsArr, ctx)
		nodes := root.FlattenNodes()

		// Check count
		if len(nodes) != 9 {
			t.Errorf("Expected 9 nodes, got %d", len(nodes))
		}
		// Check Sub Fields
		if nodes["grid"].SubFields.Len() != 3 {
			t.Errorf("Expected 2 subfields, got %d", nodes["grid"].SubFields.Len())
		}
		if nodes["grid::nested-grid"].SubFields.Len() != 1 {
			t.Errorf("Expected 1 subfields, got %d", nodes["grid"].SubFields.Len())
		}
		if nodes["card"].SubFields.Len() != 1 {
			t.Errorf("Expected 1 subfield, got %d", nodes["card"].SubFields.Len())
		}
		checkExists := func(path string) {
			_, ok := nodes[path]
			if !ok {
				t.Errorf("Expected node %s to exist", path)
			}
		}
		// FlatForm keys by DATA path; presentational layouts (grid, card)
		// have empty data paths and fall back to tree path for keying.
		// Leaf fields inside those layouts are keyed by their bare names
		// because the layouts don't contribute to the data path.
		checkExists("joe")
		checkExists("mary")
		checkExists("grid")
		checkExists("barry")
		checkExists("jerry")
		checkExists("grid::nested-grid")
		checkExists("gerry")
		checkExists("card")
		checkExists("larry")
	})

	t.Run("ensure empty form doesn't throw error", func(t *testing.T) {
		f := form.NewForm[TestForm](nodeDriver)
		ctx := basicEmptyCtx()
		_ = form.NewFormTree[TestForm](f.Resolve(ctx).FieldsArr, ctx)
	})
}
