package files

import (
	"mime"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

// An app that serves stored uploads through Load in a route of its own must
// not have an uploaded HTML or SVG file render (and run its scripts) in the
// app's origin. Images, PDFs and text still show inline.
func TestLoadServesOnlySafeTypesInline(t *testing.T) {
	storage := t.TempDir()
	uploader := NewLocalFileUploader(t.TempDir(), storage, false)
	directory := filepath.Join(storage, "attachments")
	if err := os.MkdirAll(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	cases := map[string]string{
		"page.html":   "attachment",
		"logo.svg":    "attachment",
		"notes.xhtml": "attachment",
		"photo.png":   "inline",
		"scan.pdf":    "inline",
		"readme.txt":  "inline",
	}
	index := 0
	for name, want := range cases {
		index++
		uid := "11111111-1111-4111-8111-11111111111" + string(rune('0'+index))
		if err := os.WriteFile(filepath.Join(directory, uid+UUID_DELIMITER+name), []byte("<script>alert(1)</script>"), 0o600); err != nil {
			t.Fatal(err)
		}
		recorder := httptest.NewRecorder()
		if err := uploader.Load(recorder, httptest.NewRequest(http.MethodGet, "/", nil), uid, "attachments"); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		disposition, params, err := mime.ParseMediaType(recorder.Header().Get("Content-Disposition"))
		if err != nil || disposition != want || params["filename"] != name {
			t.Errorf("%s: Content-Disposition %q, want %s with its file name", name, recorder.Header().Get("Content-Disposition"), want)
		}
		if recorder.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Errorf("%s: no X-Content-Type-Options: nosniff", name)
		}
	}
}

// A stored file is private to whoever passed the route's checks, so no
// shared cache or shared browser profile may keep it, whatever middleware
// the route has. A directive the app set itself is kept.
func TestLoadForbidsSharedCaching(t *testing.T) {
	storage := t.TempDir()
	uploader := NewLocalFileUploader(t.TempDir(), storage, false)
	directory := filepath.Join(storage, "attachments")
	if err := os.MkdirAll(directory, 0o755); err != nil {
		t.Fatal(err)
	}
	uid := "22222222-2222-4222-8222-222222222222"
	if err := os.WriteFile(filepath.Join(directory, uid+UUID_DELIMITER+"payslip.pdf"), []byte("%PDF-1.7"), 0o600); err != nil {
		t.Fatal(err)
	}

	recorder := httptest.NewRecorder()
	if err := uploader.Load(recorder, httptest.NewRequest(http.MethodGet, "/", nil), uid, "attachments"); err != nil {
		t.Fatal(err)
	}
	if got := recorder.Header().Get("Cache-Control"); got != "private, no-store" {
		t.Errorf("Cache-Control = %q, want private, no-store", got)
	}

	recorder = httptest.NewRecorder()
	recorder.Header().Set("Cache-Control", "public, max-age=60")
	if err := uploader.Load(recorder, httptest.NewRequest(http.MethodGet, "/", nil), uid, "attachments"); err != nil {
		t.Fatal(err)
	}
	if got := recorder.Header().Get("Cache-Control"); got != "public, max-age=60" {
		t.Errorf("Cache-Control = %q, want the app's own directive kept", got)
	}
}
