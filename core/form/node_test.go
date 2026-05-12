package form_test

import (
	"testing"

	"github.com/iridiumgo/iridium/bootstrap/batch"
	"github.com/iridiumgo/iridium/core/field/components"
	"github.com/iridiumgo/iridium/core/field/layout"
	"github.com/iridiumgo/iridium/core/form"
)

func TestGetNode(t *testing.T) {
	batch.RegisterUserType[TestForm]()
	t.Run("test node navigation", func(t *testing.T) {
		f := form.NewForm[TestForm](nodeDriver).
			Schema(
				components.NewInputResolvable[TestForm, string]("joe"),
				components.NewInputResolvable[TestForm, string]("mary"),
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
		// "grid" is a presentational layout (FormGrid) and contributes
		// nothing to its child's DATA path, so mary's FullPath in the
		// flat map equals just "mary" - gorilla wouldn't see the "grid"
		// segment either. Tree navigation by NAME ("./grid/mary") still
		// walks the structural tree regardless of how nodes are keyed.
		f := form.NewForm[TestForm](nodeDriver).
			Schema(
				components.NewInputResolvable[TestForm, string]("joe"),
				layout.NewGridResolvable[TestForm]("grid").
					Schema(
						components.NewInputResolvable[TestForm, string]("mary"),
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
			if targetNode.Name != "mary" {
				t.Errorf("Expected to land on 'mary', got %s", targetNode.Name)
			}
		}
		searchPath("./grid/mary")
		searchPath("././grid/mary")
		searchPath("./grid/./mary")
	})
	t.Run("test nested node navigation from bottom up", func(t *testing.T) {
		f := form.NewForm[TestForm](nodeDriver).
			Schema(
				components.NewInputResolvable[TestForm, string]("joe"),
				layout.NewGridResolvable[TestForm]("grid").
					Schema(
						components.NewInputResolvable[TestForm, string]("mary"),
					),
			)

		ctx := basicEmptyCtx()
		root := form.NewFormTree[TestForm](f.Resolve(ctx).FieldsArr, ctx)

		searchPath := func(path string) {
			nodes := root.FlattenNodes()
			// FlatForm keys by data path; mary's data path is "mary"
			// (the grid is data-transparent). Tree-walking by relative
			// path still gets us back up to the sibling "joe".
			targetNode, err := nodes["mary"].GetNode(path)
			if err != nil {
				t.Error("Expected to be able to resolve another node via path")
			}
			if targetNode.Name != "joe" {
				t.Errorf("Expected to land on 'joe', got %s", targetNode.Name)
			}
		}
		searchPath("../joe")
		searchPath("./../grid/../joe")
		searchPath("./../joe")
	})
	t.Run("test many nested and nested to nested", func(t *testing.T) {
		f := form.NewForm[TestForm](nodeDriver).
			Schema(
				components.NewInputResolvable[TestForm, string]("joe"),
				layout.NewGridResolvable[TestForm]("grid1").
					Schema(
						components.NewInputResolvable[TestForm, string]("mary"),
						layout.NewGridResolvable[TestForm]("grid2").
							Schema(
								components.NewInputResolvable[TestForm, string]("harry"),
								layout.NewGridResolvable[TestForm]("grid3").
									Schema(
										components.NewInputResolvable[TestForm, string]("barry"),
									),
							),
						layout.NewGridResolvable[TestForm]("grid4").
							Schema(
								components.NewInputResolvable[TestForm, string]("jerry"),
								layout.NewGridResolvable[TestForm]("grid5").
									Schema(
										components.NewInputResolvable[TestForm, string]("garry"),
									),
							),
					),
			)

		ctx := basicEmptyCtx()
		root := form.NewFormTree[TestForm](f.Resolve(ctx).FieldsArr, ctx)

		searchPath := func(starting string, path string, ending string) {
			nodes := root.FlattenNodes()
			if len(nodes) != 11 {
				t.Errorf("Expected 10 nodes, got %d", len(nodes))
			}
			targetNode, err := nodes[starting].GetNode(path)
			if err != nil {
				t.Error("Expected to be able to resolve another node via path")
			}
			if targetNode.Name != ending {
				t.Errorf("Expected path joe, got %s", targetNode.FullPath)
			}
		}
		// Grids are presentational - they contribute nothing to data
		// paths, so each leaf field is keyed in FlatForm by its own
		// bare name. Relative tree navigation still works via parent
		// pointers regardless of how nodes are keyed.
		searchPath("barry", "../../../../joe", "joe") // one too many out is fine if at root
		searchPath("barry", "../../../joe", "joe")
		searchPath("harry", "../grid4/grid5/garry", "garry")
	})
	t.Run("test invalid path", func(t *testing.T) {
		f := form.NewForm[TestForm](nodeDriver).
			Schema(
				components.NewInputResolvable[TestForm, string]("joe"),
				components.NewInputResolvable[TestForm, string]("barry"),
				layout.NewGridResolvable[TestForm]("grid").
					Schema(
						components.NewInputResolvable[TestForm, string]("harry"),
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
				components.NewInputResolvable[TestForm, string]("joe"),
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
