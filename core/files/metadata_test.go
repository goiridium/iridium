package files

import (
	"bytes"
	"mime/multipart"
	"net/http/httptest"
	"strings"
	"testing"
)

// uploadedFile builds the FileHeader a multipart request carries for content.
func uploadedFile(t *testing.T, name string, content []byte) *multipart.FileHeader {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	part, err := writer.CreateFormFile("upload", name)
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

// A file shorter than the 512 bytes read for sniffing was sniffed with the
// buffer's zero padding, so every small text file read as binary and a MIME
// rule for text refused it.
func TestExtractMetadataSniffsOnlyTheFilesBytes(t *testing.T) {
	tests := []struct {
		name    string
		content []byte
		want    string
	}{
		{"prices.csv", []byte("sku,price\nA1,9.99\n"), "text/plain; charset=utf-8"},
		{"data.json", []byte(`{"a":1}`), "text/plain; charset=utf-8"},
		{"note.txt", []byte(strings.Repeat("a line of text\n", 60)), "text/plain; charset=utf-8"},
		{"pixel.png", []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR"), "image/png"},
		{"empty.txt", []byte{}, "text/plain; charset=utf-8"},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			meta, err := ExtractMetadata([]*multipart.FileHeader{uploadedFile(t, test.name, test.content)})
			if err != nil {
				t.Fatal(err)
			}
			if got := meta[0].MIMEType; got != test.want {
				t.Fatalf("MIMEType = %q, want %q", got, test.want)
			}
			if meta[0].SizeBytes != int64(len(test.content)) {
				t.Fatalf("SizeBytes = %d, want %d", meta[0].SizeBytes, len(test.content))
			}
		})
	}
}
