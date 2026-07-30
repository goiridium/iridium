package layout

import "testing"

type copyTestModel struct{}

func TestFieldSetCopyPreservesBorderConfiguration(t *testing.T) {
	original := NewFieldSetResolvable[copyTestModel]("Details").HideBorder()
	copied := original.Copy().(*FieldSetResolvable[copyTestModel])

	if !copied.BorderHiddenBool.Get(nil) {
		t.Fatal("HideBorder configuration was not copied")
	}
}
