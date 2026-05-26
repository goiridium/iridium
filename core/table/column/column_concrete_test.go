package column_test

import (
	"testing"

	"github.com/iridiumgo/iridium/core/table/column"
)

type searchModel struct{ Id uint }

func (m searchModel) GetId() uint { return m.Id }

func TestColumnIsSearchable(t *testing.T) {
	t.Run("not searchable by default", func(t *testing.T) {
		c := column.NewColumn[searchModel]("name")
		if c.IsSearchable() {
			t.Error("a fresh column should not be searchable")
		}
	})

	t.Run("explicit Searchable flag", func(t *testing.T) {
		c := column.NewColumn[searchModel]("name")
		c.SearchableBool = true
		if !c.IsSearchable() {
			t.Error("expected column to be searchable when SearchableBool is set")
		}
	})

	t.Run("custom search query implies searchable", func(t *testing.T) {
		// Regression: SearchQueryUsing(...) sets UsingCustomSearchQueryBool but
		// not SearchableBool. The driver gates on IsSearchable(), so an
		// anonymous (StateFn) column with only a custom query would be skipped.
		c := column.NewColumn[searchModel]("computed")
		c.UsingCustomSearchQueryBool = true
		if !c.IsSearchable() {
			t.Error("a column with a custom search query must report as searchable")
		}
	})
}
