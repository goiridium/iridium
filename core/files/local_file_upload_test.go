package files

import (
	"context"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"testing"
)

func TestLocalFileUploaderListsDetectedMIMEType(t *testing.T) {
	tempRoot := t.TempDir()
	uploader := NewLocalFileUploader(tempRoot, t.TempDir(), false)
	directory := filepath.Join(tempRoot, "logos", ".drafts", "draft-1")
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

	listed, err := uploader.ListTempFiles(context.Background(), "logos", "draft-1")
	if err != nil {
		t.Fatalf("listing uploaded files: %v", err)
	}
	if got := listed[uid].MIME; got != "image/png" {
		t.Fatalf("expected detected MIME image/png, got %q", got)
	}
	if err := uploader.Revert(context.Background(), uid, "logos", "draft-1"); err != nil {
		t.Fatalf("reverting temporary upload: %v", err)
	}
	if _, err := os.Stat(filepath.Join(directory, uid+UUID_DELIMITER+"logo.png")); !os.IsNotExist(err) {
		t.Fatalf("expected reverted upload to be removed, got %v", err)
	}
}

// Moving a file that is already in storage reported success, so a caller
// could not tell a file it stored from one another submission stored.
func TestMovingAStoredFileReportsItAlreadyStored(t *testing.T) {
	tempRoot := t.TempDir()
	uploader := NewLocalFileUploader(tempRoot, t.TempDir(), false)
	directory := filepath.Join(tempRoot, "logos", ".drafts", "draft-1")
	if err := os.MkdirAll(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	uid := "11111111-1111-4111-8111-111111111111"
	if err := os.WriteFile(filepath.Join(directory, uid+UUID_DELIMITER+"logo.png"), []byte("logo"), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := uploader.MoveProcessed(context.Background(), uid, "logos", "draft-1"); err != nil {
		t.Fatalf("first move: %v", err)
	}
	if err := uploader.MoveProcessed(context.Background(), uid, "logos", "draft-1"); !errors.Is(err, ErrAlreadyStored) {
		t.Fatalf("second move: %v, want ErrAlreadyStored", err)
	}
}
