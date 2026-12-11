package files_test

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/goiridium/iridium/core/files"
)

func TestSweepTempRemovesOnlyOldUploads(t *testing.T) {
	root := t.TempDir()
	old := time.Now().Add(-2 * time.Hour)
	write := func(name string, at time.Time) string {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte("x"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := os.Chtimes(path, at, at); err != nil {
			t.Fatal(err)
		}
		return path
	}
	abandoned := write("posts/.drafts/owner-1/abandoned.png", old)
	fresh := write("posts/.drafts/owner-2/fresh.png", time.Now())
	emptyOld := filepath.Join(root, "posts/.drafts/owner-3")
	if err := os.MkdirAll(emptyOld, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Chtimes(emptyOld, old, old); err != nil {
		t.Fatal(err)
	}

	if err := files.SweepTemp(root, time.Hour); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(abandoned); !os.IsNotExist(err) {
		t.Error("an abandoned upload survived")
	}
	if _, err := os.Stat(fresh); err != nil {
		t.Errorf("a fresh upload was swept: %v", err)
	}
	if _, err := os.Stat(emptyOld); !os.IsNotExist(err) {
		t.Error("an old, empty draft directory survived")
	}
	if _, err := os.Stat(root); err != nil {
		t.Error("the sweep removed its root")
	}
	if err := files.SweepTemp(filepath.Join(root, "missing"), time.Hour); err != nil {
		t.Errorf("a missing root: %v", err)
	}
}
