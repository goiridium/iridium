package rules_test

import (
	"bytes"
	"mime/multipart"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/core/files"
	"github.com/iridiumgo/iridium/core/rules"
)

func uploadedMetadata(t *testing.T, name string, content []byte) rules.FileRuleData {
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
	meta, err := files.ExtractMetadata(request.MultipartForm.File["upload"])
	if err != nil {
		t.Fatal(err)
	}
	return meta[0]
}

// The upload field's Accept list is read by the browser, which matches
// "image/*" and names a .csv file text/csv. The server compared the exact
// sniffed string, so those fields refused every upload the picker allowed.
func TestAllowedMIMETypesReadsAcceptListsAsBrowsersDo(t *testing.T) {
	png := []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR")
	csv := []byte(strings.Repeat("sku,price\nA1,9.99\n", 40))
	json := []byte(`{"items":[1,2,3]}`)
	svg := []byte(`<?xml version="1.0"?><svg xmlns="http://www.w3.org/2000/svg"></svg>`)
	pdf := []byte("%PDF-1.7\n")
	zip := []byte("PK\x03\x04\x14\x00\x06\x00\x08\x00\x00\x00!\x00[Content_Types].xml")
	ole2 := []byte("\xd0\xcf\x11\xe0\xa1\xb1\x1a\xe1\x00\x00\x00\x00\x00\x00\x00\x00")
	gzip := []byte("\x1f\x8b\x08\x00\x00\x00\x00\x00\x00\x03")
	wav := []byte("RIFF\x24\x08\x00\x00WAVEfmt \x10\x00\x00\x00\x01\x00\x01\x00")
	ogg := []byte("OggS\x00\x02\x00\x00\x00\x00\x00\x00\x00\x00")
	jpeg := []byte("\xff\xd8\xff\xe0\x00\x10JFIF\x00")

	tests := []struct {
		accept  []string
		name    string
		content []byte
		allowed bool
	}{
		{[]string{"image/*"}, "logo.png", png, true},
		{[]string{"image/png"}, "logo.png", png, true},
		{[]string{"IMAGE/PNG"}, "logo.png", png, true},
		{[]string{"text/plain"}, "notes.txt", csv, true},
		{[]string{"text/csv"}, "prices.csv", csv, true},
		{[]string{"application/json"}, "data.json", json, true},
		{[]string{"image/svg+xml"}, "icon.svg", svg, true},
		{[]string{"text/plain; charset=utf-8"}, "notes.txt", csv, true},
		{[]string{"*/*"}, "doc.pdf", pdf, true},
		// Still refused: another family, or binary content under a text type.
		{[]string{"image/*"}, "doc.pdf", pdf, false},
		{[]string{"text/csv"}, "logo.png", png, false},
		{[]string{"application/json"}, "doc.pdf", pdf, false},
		{[]string{"image/png"}, "notes.txt", csv, false},
		{[]string{"image/svg+xml"}, "logo.png", png, false},
		{[]string{""}, "logo.png", png, false},
		// Binary formats sniffing names differently.
		{[]string{"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"}, "book.xlsx", zip, true},
		{[]string{"application/vnd.openxmlformats-officedocument.wordprocessingml.document"}, "letter.docx", zip, true},
		{[]string{"application/vnd.oasis.opendocument.spreadsheet"}, "book.ods", zip, true},
		{[]string{"application/msword"}, "letter.doc", ole2, true},
		{[]string{"application/vnd.ms-excel"}, "book.xls", ole2, true},
		{[]string{"application/gzip"}, "dump.gz", gzip, true},
		{[]string{"audio/wav"}, "clip.wav", wav, true},
		{[]string{"audio/*"}, "clip.ogg", ogg, true},
		{[]string{"audio/ogg"}, "clip.ogg", ogg, true},
		{[]string{"image/jpg"}, "photo.jpg", jpeg, true},
		// The aliases don't widen a family: an image type takes no text or
		// archive, and a spreadsheet type no PNG.
		{[]string{"image/*"}, "notes.txt", csv, false},
		{[]string{"image/*"}, "icon.svg", svg, false},
		{[]string{"audio/*"}, "book.xlsx", zip, false},
		{[]string{"application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"}, "logo.png", png, false},
		{[]string{"application/gzip"}, "book.xlsx", zip, false},
	}
	for _, test := range tests {
		rule := rules.AllowedMIMETypes(test.accept)
		err := rule.ValidationCallback(nil, []rules.FileRuleData{uploadedMetadata(t, test.name, test.content)})
		if allowed := err == nil; allowed != test.allowed {
			t.Errorf("Accept %q, %s: allowed %v, want %v (%v)", test.accept, test.name, allowed, test.allowed, err)
		}
	}
}

// A declared type that sniffs under a generic name (binary data, a zip
// archive, plain text, XML) took every file with that name: application/msword
// took a program, the xlsx type any zip archive. Such a match also needs one
// of the declared type's extensions.
func TestAGenericSniffedNameNeedsTheDeclaredTypesExtension(t *testing.T) {
	exe := []byte("MZ\x90\x00\x03\x00\x00\x00\x04\x00\x00\x00\xff\xff\x00\x00")
	ole2 := []byte("\xd0\xcf\x11\xe0\xa1\xb1\x1a\xe1\x00\x00\x00\x00\x00\x00\x00\x00")
	zip := []byte("PK\x03\x04\x14\x00\x06\x00\x08\x00\x00\x00!\x00[Content_Types].xml")
	csv := []byte(strings.Repeat("sku,price\nA1,9.99\n", 40))
	svg := []byte(`<?xml version="1.0"?><svg xmlns="http://www.w3.org/2000/svg"></svg>`)
	jpeg := []byte("\xff\xd8\xff\xe0\x00\x10JFIF\x00")
	xlsx := "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet"

	tests := []struct {
		accept  []string
		name    string
		content []byte
		allowed bool
	}{
		{[]string{"application/msword"}, "setup.exe", exe, false},
		{[]string{"application/msword"}, "letter.DOC", ole2, true},
		{[]string{"application/vnd.ms-excel"}, "letter.doc", ole2, false},
		{[]string{xlsx}, "backup.zip", zip, false},
		{[]string{xlsx}, "Book.XLSX", zip, true},
		{[]string{"text/csv"}, "notes.txt", csv, false},
		{[]string{"application/json"}, "notes.txt", csv, false},
		{[]string{"image/svg+xml"}, "feed.xml", svg, false},
		{[]string{"application/xml"}, "feed.xml", svg, true},
		// A specific other name needs no extension, and a declared generic
		// type takes any file of that type.
		{[]string{"image/jpg"}, "upload.bin", jpeg, true},
		{[]string{"application/octet-stream"}, "setup.exe", exe, true},
		{[]string{"application/zip"}, "backup.zip", zip, true},
		{[]string{"text/plain"}, "prices.csv", csv, true},
	}
	for _, test := range tests {
		rule := rules.AllowedMIMETypes(test.accept)
		err := rule.ValidationCallback(nil, []rules.FileRuleData{uploadedMetadata(t, test.name, test.content)})
		if allowed := err == nil; allowed != test.allowed {
			t.Errorf("Accept %q, %s: allowed %v, want %v (%v)", test.accept, test.name, allowed, test.allowed, err)
		}
	}
}
