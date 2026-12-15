package files_test

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"testing"

	"github.com/goiridium/iridium/core/files"
)

// The local driver finds one stored file by its ID without describing the
// directory's other files, and reports a file that isn't there as none.
func TestLocalStatStorageFileFindsOneFile(t *testing.T) {
	storage := t.TempDir()
	uploader := files.NewLocalFileUploader(t.TempDir(), storage, false)
	directory := filepath.Join(storage, "documents")
	if err := os.MkdirAll(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	const id = "11111111-1111-4111-8111-111111111111"
	if err := os.WriteFile(filepath.Join(directory, id+files.UUID_DELIMITER+"notes.txt"), []byte("hello"), 0o600); err != nil {
		t.Fatal(err)
	}
	// Another record's file, unreadable: describing it would fail.
	other := filepath.Join(directory, "22222222-2222-4222-8222-222222222222"+files.UUID_DELIMITER+"secret.txt")
	if err := os.WriteFile(other, []byte("x"), 0o000); err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	got, err := uploader.StatStorageFile(ctx, id, "documents")
	if err != nil {
		t.Fatal(err)
	}
	if got == nil || got.Name != "notes.txt" || got.Size != 5 || got.Extension != ".txt" {
		t.Fatalf("StatStorageFile = %+v, want notes.txt, 5 bytes", got)
	}
	for _, missing := range []struct{ id, directory string }{
		{"33333333-3333-4333-8333-333333333333", "documents"},
		{id, "elsewhere"},
		{"not-an-id", "documents"},
	} {
		if got, err := uploader.StatStorageFile(ctx, missing.id, missing.directory); got != nil || err != nil {
			t.Errorf("StatStorageFile(%q, %q) = %+v, %v; want none", missing.id, missing.directory, got, err)
		}
	}
}

// countingDriver keeps stored files in memory and counts how it is asked
// for them.
type countingDriver struct {
	files.FilePondDriver
	stored   map[string]*files.FileReadData
	stats    int
	listings int
	failOn   string
}

func (d *countingDriver) StatStorageFile(_ context.Context, id, _ string) (*files.FileReadData, error) {
	d.stats++
	if id == d.failOn {
		return nil, errors.New("storage is down")
	}
	return d.stored[id], nil
}

func (d *countingDriver) ListStorageFiles(context.Context, string) (map[string]*files.FileReadData, error) {
	d.listings++
	return d.stored, nil
}

// StoredFiles looks each ID up once, never lists the directory, and leaves
// out the IDs with no stored file.
func TestStoredFilesLooksEachFileUpWithoutListing(t *testing.T) {
	driver := &countingDriver{stored: map[string]*files.FileReadData{
		"a": {Name: "a.png"},
		"b": {Name: "b.png"},
		"c": {Name: "c.png"},
	}}
	got, err := files.StoredFiles(context.Background(), driver, "documents", "a", "missing", "a", "", "b")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got["a"] == nil || got["b"] == nil {
		t.Errorf("StoredFiles = %v, want a and b", got)
	}
	if driver.listings != 0 || driver.stats != 3 {
		t.Errorf("%d listings and %d lookups, want none and 3", driver.listings, driver.stats)
	}

	driver.failOn = "b"
	if _, err := files.StoredFiles(context.Background(), driver, "documents", "a", "b"); err == nil {
		t.Error("a failed lookup was not returned")
	}
}
