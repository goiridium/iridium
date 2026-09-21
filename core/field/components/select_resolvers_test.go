package components

import (
	"bytes"
	"mime/multipart"
	"net/http/httptest"
	"net/url"
	"testing"
)

func TestSelectSearchValueReadsQueryAndFormSearches(t *testing.T) {
	t.Run("query takes precedence", func(t *testing.T) {
		request := httptest.NewRequest("POST", "/search?q=query", bytes.NewBufferString("q=body"))
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

		got, err := selectSearchValue(request)
		if err != nil {
			t.Fatalf("selectSearchValue returned an error: %v", err)
		}
		if got != "query" {
			t.Fatalf("selectSearchValue = %q, want query", got)
		}
	})

	t.Run("urlencoded body", func(t *testing.T) {
		request := httptest.NewRequest("POST", "/search", bytes.NewBufferString(url.Values{"q": {"Ada"}}.Encode()))
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")

		got, err := selectSearchValue(request)
		if err != nil {
			t.Fatalf("selectSearchValue returned an error: %v", err)
		}
		if got != "Ada" {
			t.Fatalf("selectSearchValue = %q, want Ada", got)
		}
	})

	t.Run("multipart body", func(t *testing.T) {
		var body bytes.Buffer
		writer := multipart.NewWriter(&body)
		if err := writer.WriteField("q", "Ada"); err != nil {
			t.Fatalf("write multipart search: %v", err)
		}
		if err := writer.Close(); err != nil {
			t.Fatalf("close multipart search: %v", err)
		}

		request := httptest.NewRequest("POST", "/search", &body)
		request.Header.Set("Content-Type", writer.FormDataContentType())

		got, err := selectSearchValue(request)
		if err != nil {
			t.Fatalf("selectSearchValue returned an error: %v", err)
		}
		if got != "Ada" {
			t.Fatalf("selectSearchValue = %q, want Ada", got)
		}
	})
}
