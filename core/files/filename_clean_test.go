package files

import (
	"bytes"
	"context"
	"mime/multipart"
	"net/http/httptest"
	"net/textproto"
	"os"
	"path/filepath"
	"testing"
)

// uploadedFileWithDisposition builds the FileHeader of a part sent with the
// given Content-Disposition, as any client can send it.
func uploadedFileWithDisposition(t *testing.T, disposition string, content []byte) *multipart.FileHeader {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreatePart(textproto.MIMEHeader{
		"Content-Disposition": {disposition},
		"Content-Type":        {"application/octet-stream"},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(content); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	request := httptest.NewRequest("POST", "/upload", &body)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	if err := request.ParseMultipartForm(1 << 20); err != nil {
		t.Fatal(err)
	}
	return request.MultipartForm.File["upload"][0]
}

// An upload's file name comes from the request, and an RFC 2231 filename*
// can carry a newline. The name went into the stored file's name, which the
// janitor logs, so one upload could add a forged line to the log. Control
// characters, line separators and bidirectional controls become underscores,
// in the metadata and in the name the uploader stores.
func TestUploadedFileNamesLoseLineBreaksAndBidiControls(t *testing.T) {
	cases := map[string]string{
		"report%0A%5BERROR%5D%20forged.txt": "report_[ERROR] forged.txt",
		"invoice%E2%80%AEfdp.exe":           "invoice_fdp.exe",
		"tab%09and%E2%80%A8line.txt":        "tab_and_line.txt",
		"caf%C3%A9%20menu.pdf":              "café menu.pdf",
	}
	for encoded, want := range cases {
		t.Run(want, func(t *testing.T) {
			header := uploadedFileWithDisposition(t, `form-data; name="upload"; filename*=utf-8''`+encoded, []byte("x"))
			meta, err := ExtractMetadata([]*multipart.FileHeader{header})
			if err != nil {
				t.Fatal(err)
			}
			if got := meta[0].FilenameUnsafe; got != want {
				t.Fatalf("FilenameUnsafe = %q, want %q", got, want)
			}

			// A name set on the metadata by other code is cleaned when stored.
			meta[0].FilenameUnsafe = header.Filename
			temp := t.TempDir()
			uploader := NewLocalFileUploader(temp, t.TempDir(), false)
			uid, err := uploader.Process(context.Background(), meta, "attachments", "draft-1")
			if err != nil {
				t.Fatal(err)
			}
			entries, err := os.ReadDir(filepath.Join(temp, "attachments", ".drafts", "draft-1"))
			if err != nil || len(entries) != 1 {
				t.Fatalf("stored files: %v, %v", entries, err)
			}
			if got := entries[0].Name(); got != uid+UUID_DELIMITER+want {
				t.Fatalf("stored file name = %q, want %q", got, uid+UUID_DELIMITER+want)
			}
		})
	}
}
