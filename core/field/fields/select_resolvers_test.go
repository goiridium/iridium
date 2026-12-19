package fields

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"testing"

	"github.com/goiridium/iridium/internal/apptest"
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

	// Pasted text often carries spaces around it, which no option has.
	t.Run("spaces around a search are dropped", func(t *testing.T) {
		body := httptest.NewRequest("POST", "/search", bytes.NewBufferString(url.Values{"q": {" Ada "}}.Encode()))
		body.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		for _, request := range []*http.Request{httptest.NewRequest("GET", "/search?q="+url.QueryEscape(" Ada \t"), nil), body} {
			got, err := selectSearchValue(request)
			if err != nil {
				t.Fatalf("selectSearchValue returned an error: %v", err)
			}
			if got != "Ada" {
				t.Fatalf("selectSearchValue = %q, want Ada", got)
			}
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

// A select's search route parsed a multipart body with ParseMultipartForm
// alone, which spills file parts to temporary files with no limit. It now
// stops reading at the form size limit and refuses the search.
func TestSelectSearchValueStopsReadingAtTheFormSizeLimit(t *testing.T) {
	const limit = 64 << 10
	oldMax, oldMemory := apptest.Config().MaxMultiPartFormSizeBytes, apptest.Config().MultiPartFormSizeBytes
	apptest.Config().MaxMultiPartFormSizeBytes, apptest.Config().MultiPartFormSizeBytes = limit, 8<<10
	t.Cleanup(func() {
		apptest.Config().MaxMultiPartFormSizeBytes, apptest.Config().MultiPartFormSizeBytes = oldMax, oldMemory
	})

	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField("q", "Ada"); err != nil {
		t.Fatal(err)
	}
	part, err := writer.CreateFormFile("padding", "padding.bin")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(bytes.Repeat([]byte("x"), 1<<20)); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	counter := &countingBody{r: &body}
	request := httptest.NewRequest("POST", "/search", counter)
	request.Header.Set("Content-Type", writer.FormDataContentType())
	request.ContentLength = -1
	t.Cleanup(func() {
		if request.MultipartForm != nil {
			_ = request.MultipartForm.RemoveAll()
		}
	})

	if got, err := selectSearchValue(request); err == nil {
		t.Fatalf("selectSearchValue = %q with no error; want the oversized body refused", got)
	}
	if counter.read > limit+1 {
		t.Fatalf("read %d bytes of the body; want no more than %d", counter.read, limit+1)
	}
}

type countingBody struct {
	r    io.Reader
	read int64
}

func (c *countingBody) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.read += int64(n)
	return n, err
}
