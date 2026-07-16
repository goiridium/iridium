package files

import (
	"encoding/base64"
	"os"
	"path/filepath"
	"testing"
)

func TestLocalFileUploaderListsDetectedMimeType(t *testing.T) {
	tempRoot := t.TempDir()
	uploader := NewLocalFileUploader(tempRoot, t.TempDir(), false)
	directory := filepath.Join(tempRoot, "logos")
	if err := os.MkdirAll(directory, 0o755); err != nil {
		t.Fatalf("creating upload directory: %v", err)
	}

	png, err := base64.StdEncoding.DecodeString("iVBORw0KGgoAAAANSUhEUgAAAAEAAAABCAQAAAC1HAwCAAAAC0lEQVR42mNk+A8AAQUBAScY42YAAAAASUVORK5CYII=")
	if err != nil {
		t.Fatalf("decoding PNG fixture: %v", err)
	}
	uid := "11111111-1111-4111-8111-111111111111"
	if err := os.WriteFile(filepath.Join(directory, uid+UUID_DELIMITER+"logo.png"), png, 0o600); err != nil {
		t.Fatalf("writing PNG fixture: %v", err)
	}

	listed, err := uploader.ListTempFiles("logos")
	if err != nil {
		t.Fatalf("listing uploaded files: %v", err)
	}
	if got := listed[uid].Mime; got != "image/png" {
		t.Fatalf("expected detected MIME image/png, got %q", got)
	}
	if err := uploader.Revert(uid, "logos"); err != nil {
		t.Fatalf("reverting temporary upload: %v", err)
	}
	if _, err := os.Stat(filepath.Join(directory, uid+UUID_DELIMITER+"logo.png")); !os.IsNotExist(err) {
		t.Fatalf("expected reverted upload to be removed, got %v", err)
	}
}
