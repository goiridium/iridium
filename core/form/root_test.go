package form_test

import (
	"strings"
	"testing"

	"github.com/goiridium/iridium/bootstrap/batch"
	"github.com/goiridium/iridium/core/driver/slicedriver"
	"github.com/goiridium/iridium/core/field/components"
	"github.com/goiridium/iridium/core/field/layout"
	"github.com/goiridium/iridium/core/form"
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

	t.Run("duplicate data paths panic", func(t *testing.T) {
		f := form.NewForm[TestForm](nodeDriver).
			Schema(
				layout.NewGridResolvable[TestForm]("left").
					Schema(
						components.NewInputResolvable[TestForm, string]("name"),
						components.NewInputResolvable[TestForm, string]("age"),
					),
				layout.NewGridResolvable[TestForm]("right").
					Schema(
						components.NewSelectResolvable[TestForm, string]("name"),
						components.NewSelectResolvable[TestForm, string]("age"),
					),
			)

		ctx := basicEmptyCtx()
		root := form.NewFormTree[TestForm](f.Resolve(ctx).FieldsArr, ctx)

		defer func() {
			recovered := recover()
			if recovered == nil {
				t.Fatal("expected duplicate form data paths to panic")
			}
			message, ok := recovered.(string)
			if !ok {
				t.Fatalf("expected string panic, got %T", recovered)
			}
			for _, expected := range []string{
				"left::name",
				"right::name",
				`data path "name"`,
				"left::age",
				"right::age",
				`data path "age"`,
			} {
				if !strings.Contains(message, expected) {
					t.Fatalf("expected panic %q to contain %q", message, expected)
				}
			}
		}()

		root.FlattenNodes()
	})

	// Two fields with one name side by side: the second replaced the first in
	// the tree before the duplicate check could see it, so the first field
	// silently vanished.
	t.Run("duplicate names at one level panic", func(t *testing.T) {
		f := form.NewForm[TestForm](nodeDriver).
			Schema(
				components.NewInputResolvable[TestForm, string]("name"),
				components.NewSelectResolvable[TestForm, string]("name"),
			)
		ctx := basicEmptyCtx()

		defer func() {
			recovered := recover()
			if recovered == nil {
				t.Fatal("two fields named \"name\" at one level didn't panic")
			}
			message, ok := recovered.(string)
			if !ok || !strings.Contains(message, `data path "name"`) {
				t.Fatalf("expected the duplicate data path panic, got %v", recovered)
			}
		}()

		root := form.NewFormTree[TestForm](f.Resolve(ctx).FieldsArr, ctx)
		root.FlattenNodes()
	})
}
