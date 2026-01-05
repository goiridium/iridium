package form_test

import (
	"testing"

	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/layout"
	"github.com/iridiumgo/iridium/core/form"
)

func TestGetNode(t *testing.T) {
	t.Run("test node navigation", func(t *testing.T) {
		f := form.NewForm[TestForm](nodeDriver).
			Schema(
				components.NewInputResolvable[TestForm]("joe"),
				components.NewInputResolvable[TestForm]("mary"),
			)

		ctx := basicEmptyCtx()
		root := form.NewFormTree[TestForm](f.Resolve(ctx).FieldsArr, ctx)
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
		f := form.NewForm[TestForm](nodeDriver).
			Schema(
				components.NewInputResolvable[TestForm]("joe"),
				layout.NewGridResolvable[TestForm]("grid").
					Schema(
						components.NewInputResolvable[TestForm]("mary"),
					),
			)

		ctx := basicEmptyCtx()
		root := form.NewFormTree[TestForm](f.Resolve(ctx).FieldsArr, ctx)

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
		f := form.NewForm[TestForm](nodeDriver).
			Schema(
				components.NewInputResolvable[TestForm]("joe"),
				layout.NewGridResolvable[TestForm]("grid").
					Schema(
						components.NewInputResolvable[TestForm]("mary"),
					),
			)

		ctx := basicEmptyCtx()
		root := form.NewFormTree[TestForm](f.Resolve(ctx).FieldsArr, ctx)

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
		f := form.NewForm[TestForm](nodeDriver).
			Schema(
				components.NewInputResolvable[TestForm]("joe"),
				layout.NewGridResolvable[TestForm]("grid1").
					Schema(
						components.NewInputResolvable[TestForm]("mary"),
						layout.NewGridResolvable[TestForm]("grid2").
							Schema(
								components.NewInputResolvable[TestForm]("harry"),
								layout.NewGridResolvable[TestForm]("grid3").
									Schema(
										components.NewInputResolvable[TestForm]("barry"),
									),
							),
						layout.NewGridResolvable[TestForm]("grid4").
							Schema(
								components.NewInputResolvable[TestForm]("jerry"),
								layout.NewGridResolvable[TestForm]("grid5").
									Schema(
										components.NewInputResolvable[TestForm]("garry"),
									),
							),
					),
			)

		ctx := basicEmptyCtx()
		root := form.NewFormTree[TestForm](f.Resolve(ctx).FieldsArr, ctx)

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
		f := form.NewForm[TestForm](nodeDriver).
			Schema(
				components.NewInputResolvable[TestForm]("joe"),
				components.NewInputResolvable[TestForm]("barry"),
				layout.NewGridResolvable[TestForm]("grid").
					Schema(
						components.NewInputResolvable[TestForm]("harry"),
					),
			)
		ctx := basicEmptyCtx()
		root := form.NewFormTree[TestForm](f.Resolve(ctx).FieldsArr, ctx)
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
		f := form.NewForm[TestForm](nodeDriver).
			Schema(
				components.NewInputResolvable[TestForm]("joe"),
			)
		ctx := basicEmptyCtx()
		root := form.NewFormTree[TestForm](f.Resolve(ctx).FieldsArr, ctx)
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
