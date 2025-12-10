package form_test

import (
	"testing"

	"github.com/iridiumgo/iridium/core/driver/arraydriver"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/layout"
	"github.com/iridiumgo/iridium/core/form"
)

var nodeDriver *arraydriver.ArrayDriver[NodeTestStruct]

func TestPopulate(t *testing.T) {
	t.Run("test form tree population", func(t *testing.T) {
		f := form.NewForm[NodeTestStruct]("test", nodeDriver).
			Schema(
				components.NewInputResolvable[NodeTestStruct]("joe"),
				components.NewInputResolvable[NodeTestStruct]("mary"),
				layout.NewGridResolvable[NodeTestStruct]("grid").
					Schema(
						components.NewInputResolvable[NodeTestStruct]("barry"),
						components.NewSelectResolvable[NodeTestStruct]("jerry"),
						layout.NewGridResolvable[NodeTestStruct]("nested-grid").
							Schema(
								components.NewInputResolvable[NodeTestStruct]("gerry"),
							),
					),
				layout.NewCardResolvable[NodeTestStruct]("card").
					Schema(
						components.NewInputResolvable[NodeTestStruct]("larry"),
					),
			)

		root := form.NewFormTree[NodeTestStruct](f.FieldsArr)
		nodes := root.FlattenNodes()

		// Check count
		if len(nodes) != 9 {
			t.Errorf("Expected 9 nodes, got %d", len(nodes))
		}
		// Check Sub Fields
		if nodes["grid"].SubFields.Len() != 3 {
			t.Errorf("Expected 2 subfields, got %d", nodes["grid"].SubFields.Len())
		}
		if nodes["grid+nested-grid"].SubFields.Len() != 1 {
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
		checkExists("joe")
		checkExists("mary")
		checkExists("grid")
		checkExists("grid+barry")
		checkExists("grid+jerry")
		checkExists("grid+nested-grid")
		checkExists("grid+nested-grid+gerry")
		checkExists("card")
		checkExists("card+larry")
	})

	t.Run("ensure empty form doesn't throw error", func(t *testing.T) {
		f := form.NewForm[NodeTestStruct]("test", nodeDriver)
		_ = form.NewFormTree[NodeTestStruct](f.FieldsArr)
	})
}
