package fields

import (
	"testing"

	"github.com/goiridium/iridium/core/context/ctxform"
	"github.com/goiridium/iridium/core/rules"
)

type copyTestModel struct{}

func TestSwitchCopyPreservesSwitchConfiguration(t *testing.T) {
	original := NewSwitch[copyTestModel]("Enabled").Checkbox()
	copied := original.Copy().(*SwitchResolvable[copyTestModel])

	if copied.SwitchBlockResolvable == nil {
		t.Fatal("SwitchBlockResolvable was not copied")
	}
	if !copied.CheckboxBool.Get(nil) {
		t.Fatal("Checkbox configuration was not copied")
	}
}

func TestFileUploadCopyPreservesConfiguration(t *testing.T) {
	visibility := func(_ *ctxform.Field[copyTestModel], fileUID string) bool {
		return fileUID == "visible"
	}
	original := NewFileUpload[copyTestModel]("Files").
		Path("documents").
		StorageMaxFileCount(4).
		TempMaxFileCount(9).
		StorageMaxDirSize(1000).
		TempMaxDirSize(1500).
		Visibility(visibility).
		AcceptLabels([]string{"PDF"}).
		FileRules(rules.MaxFileCount(4))

	copied := original.Copy().(*FileUploadResolvable[copyTestModel])

	if got := copied.PathStr.Get(nil); got != "documents" {
		t.Fatalf("PathStr = %q, want documents", got)
	}
	if got := copied.MaxStorageFileCountInt.Get(nil); got != 4 {
		t.Fatalf("MaxStorageFileCountInt = %d, want 4", got)
	}
	if got := copied.MaxTempFileCountInt.Get(nil); got != 9 {
		t.Fatalf("MaxTempFileCountInt = %d, want 9", got)
	}
	if got := copied.MaxStorageDirSizeBytesInt.Get(nil); got != 1000 {
		t.Fatalf("MaxStorageDirSizeBytesInt = %d, want 1000", got)
	}
	if got := copied.MaxTempDirBytesInt.Get(nil); got != 1500 {
		t.Fatalf("MaxTempDirBytesInt = %d, want 1500", got)
	}
	if got := copied.AcceptLabelsArr.Get(nil); len(got) != 1 || got[0] != "PDF" {
		t.Fatalf("AcceptLabelsArr = %q, want PDF", got)
	}
	if copied.VisibilityFn == nil || !copied.VisibilityFn(nil, "visible") {
		t.Fatal("Visibility callback was not copied")
	}
	if len(copied.RulesArr) != 1 {
		t.Fatalf("RulesArr contains %d rules, want 1", len(copied.RulesArr))
	}

	copied.RulesArr = append(copied.RulesArr, rules.MaxFilenameLength(12))
	if len(original.RulesArr) != 1 {
		t.Fatal("RulesArr copy shares its slice backing array with the original")
	}
}
