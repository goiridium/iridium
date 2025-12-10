package form_test

import (
	"testing"

	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/layout"
	"github.com/iridiumgo/iridium/core/form"
)

func TestGetNode(t *testing.T) {
	t.Run("test node navigation", func(t *testing.T) {
		f := form.NewForm[NodeTestStruct]("test", nodeDriver).
			Schema(
				components.NewInputResolvable[NodeTestStruct]("joe"),
				components.NewInputResolvable[NodeTestStruct]("mary"),
			)

		root := form.NewFormTree[NodeTestStruct](f.FieldsArr)
		nodes := root.FlattenNodes()
		targetNode, err := nodes["joe"].GetNode("mary")
		if err != nil {
			t.Error("Expected to be able to resolve another node via path")
		}
		if targetNode.FullPath != "mary" {
			t.Errorf("Expected path mary, got %s", targetNode.FullPath)
		}
	})

	t.Run("test nested node navigation", func(t *testing.T) {
		f := form.NewForm[NodeTestStruct]("test", nodeDriver).
			Schema(
				components.NewInputResolvable[NodeTestStruct]("joe"),
				layout.NewGridResolvable[NodeTestStruct]("grid").
					Schema(
						components.NewInputResolvable[NodeTestStruct]("mary"),
					),
			)

		root := form.NewFormTree[NodeTestStruct](f.FieldsArr)

		searchPath := func(path string) {
			nodes := root.FlattenNodes()
			targetNode, err := nodes["joe"].GetNode(path)
			if err != nil {
				t.Error("Expected to be able to resolve another node via path")
			}
			if targetNode.FullPath != "grid+mary" {
				t.Errorf("Expected path mary, got %s", targetNode.FullPath)
			}
		}
		searchPath("./grid/mary")
		searchPath("././grid/mary")
		searchPath("./grid/./mary")
	})
	t.Run("test nested node navigation from bottom up", func(t *testing.T) {
		f := form.NewForm[NodeTestStruct]("test", nodeDriver).
			Schema(
				components.NewInputResolvable[NodeTestStruct]("joe"),
				layout.NewGridResolvable[NodeTestStruct]("grid").
					Schema(
						components.NewInputResolvable[NodeTestStruct]("mary"),
					),
			)

		root := form.NewFormTree[NodeTestStruct](f.FieldsArr)

		searchPath := func(path string) {
			nodes := root.FlattenNodes()
			targetNode, err := nodes["grid+mary"].GetNode(path)
			if err != nil {
				t.Error("Expected to be able to resolve another node via path")
			}
			if targetNode.FullPath != "joe" {
				t.Errorf("Expected path joe, got %s", targetNode.FullPath)
			}
		}
		searchPath("../joe")
		searchPath("./../grid/../joe")
		searchPath("./../joe")
	})
	t.Run("test many nested and nested to nested", func(t *testing.T) {
		f := form.NewForm[NodeTestStruct]("test", nodeDriver).
			Schema(
				components.NewInputResolvable[NodeTestStruct]("joe"),
				layout.NewGridResolvable[NodeTestStruct]("grid1").
					Schema(
						components.NewInputResolvable[NodeTestStruct]("mary"),
						layout.NewGridResolvable[NodeTestStruct]("grid2").
							Schema(
								components.NewInputResolvable[NodeTestStruct]("harry"),
								layout.NewGridResolvable[NodeTestStruct]("grid3").
									Schema(
										components.NewInputResolvable[NodeTestStruct]("barry"),
									),
							),
						layout.NewGridResolvable[NodeTestStruct]("grid4").
							Schema(
								components.NewInputResolvable[NodeTestStruct]("jerry"),
								layout.NewGridResolvable[NodeTestStruct]("grid5").
									Schema(
										components.NewInputResolvable[NodeTestStruct]("garry"),
									),
							),
					),
			)

		root := form.NewFormTree[NodeTestStruct](f.FieldsArr)

		searchPath := func(starting string, path string, ending string) {
			nodes := root.FlattenNodes()
			targetNode, err := nodes[starting].GetNode(path)
			if err != nil {
				t.Error("Expected to be able to resolve another node via path")
			}
			if targetNode.Name != ending {
				t.Errorf("Expected path joe, got %s", targetNode.FullPath)
			}
		}
		searchPath("grid1+grid2+grid3+barry", "../../../../joe", "joe") // one too many out is fine if at root
		searchPath("grid1+grid2+grid3+barry", "../../../joe", "joe")
		searchPath("grid1+grid2+harry", "../grid4/grid5/garry", "garry")
	})
	t.Run("test invalid path", func(t *testing.T) {
		f := form.NewForm[NodeTestStruct]("test", nodeDriver).
			Schema(
				components.NewInputResolvable[NodeTestStruct]("joe"),
				components.NewInputResolvable[NodeTestStruct]("barry"),
				layout.NewGridResolvable[NodeTestStruct]("grid").
					Schema(
						components.NewInputResolvable[NodeTestStruct]("harry"),
					),
			)
		root := form.NewFormTree[NodeTestStruct](f.FieldsArr)
		search := func(path string) {
			_, err := root.FlattenNodes()["joe"].GetNode(path)
			if err == nil {
				t.Errorf("Expected to get an error when trying to navigate to a non-existent node. Path: %s", path)
			}
		}
		search("mary")
		search("../grid/sammy")
		search("../grid/larry/sammy")
		search("")
		search("........../././..//")
		search("???/dawd")
		search("=dwpa=rti34=0tkgks[")
	})
	t.Run("can search for itself", func(t *testing.T) {
		f := form.NewForm[NodeTestStruct]("test", nodeDriver).
			Schema(
				components.NewInputResolvable[NodeTestStruct]("joe"),
			)
		root := form.NewFormTree[NodeTestStruct](f.FieldsArr)
		search := func(path string) {
			node, err := root.FlattenNodes()["joe"].GetNode(path)
			if err != nil {
				t.Errorf("Did not expect an error with path: %s", path)
			}
			if node.FullPath != "joe" {
				t.Errorf("Expected to get the node itself, got %s", node.FullPath)
			}
		}
		search("./joe")
		search("joe")
		search(".")
	})
}
