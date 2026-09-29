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
	}
	for _, test := range tests {
		rule := rules.AllowedMIMETypes(test.accept)
		err := rule.ValidationCallback(nil, []rules.FileRuleData{uploadedMetadata(t, test.name, test.content)})
		if allowed := err == nil; allowed != test.allowed {
			t.Errorf("Accept %q, %s: allowed %v, want %v (%v)", test.accept, test.name, allowed, test.allowed, err)
		}
	}
}
