package helpers

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/goiridium/iridium/internal/apptest"
)

// A form body was parsed with ParseMultipartForm alone, whose limit bounds
// only the memory it uses: file parts past it went to temporary files however
// large they were. MaxMultiPartFormSizeBytes, documented as a hard stop, was
// read only by an opt-in middleware. GetFormData now stops reading a body at
// that limit and refuses the form with 413.
func TestGetFormDataStopsReadingABodyPastTheFormSizeLimit(t *testing.T) {
	const limit = 64 << 10
	setFormLimits(t, limit, 8<<10)

	t.Run("multipart body of unstated length", func(t *testing.T) {
		body, contentType := multipartUpload(t, 1<<20)
		counter := &countingReader{r: body}
		request := httptest.NewRequest(http.MethodPost, "/forms", counter)
		request.Header.Set("Content-Type", contentType)
		request.ContentLength = -1

		data, err := GetFormData(request)
		removeUploads(t, request)
		assertRequestTooLarge(t, data, err)
		if counter.read > limit+1 {
			t.Fatalf("read %d bytes of the body; want no more than %d", counter.read, limit+1)
		}
	})

	t.Run("multipart body stating its length", func(t *testing.T) {
		body, contentType := multipartUpload(t, 1<<20)
		length := int64(body.Len())
		counter := &countingReader{r: body}
		request := httptest.NewRequest(http.MethodPost, "/forms", counter)
		request.Header.Set("Content-Type", contentType)
		request.ContentLength = length

		data, err := GetFormData(request)
		removeUploads(t, request)
		assertRequestTooLarge(t, data, err)
		if counter.read != 0 {
			t.Fatalf("read %d bytes of a body stated as too large; want none", counter.read)
		}
	})

	t.Run("URL-encoded body", func(t *testing.T) {
		counter := &countingReader{r: strings.NewReader(urlEncodedFields(4, 30<<10))}
		request := httptest.NewRequest(http.MethodPost, "/forms", counter)
		request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		request.ContentLength = -1

		data, err := GetFormData(request)
		assertRequestTooLarge(t, data, err)
		if counter.read > limit+1 {
			t.Fatalf("read %d bytes of the body; want no more than %d", counter.read, limit+1)
		}
	})

	t.Run("multipart body within the limit", func(t *testing.T) {
		body, contentType := multipartUpload(t, 16<<10)
		request := httptest.NewRequest(http.MethodPost, "/forms", body)
		request.Header.Set("Content-Type", contentType)

		data, err := GetFormData(request)
		removeUploads(t, request)
		if err != nil {
			t.Fatalf("get form data: %v", err)
		}
		if data.Values.Get("Name") != "Iridium" || len(data.Files["File"]) != 1 || data.Files["File"][0].Size != 16<<10 {
			t.Fatalf("form within the limit was not parsed whole: values %v, files %v", data.Values, data.Files)
		}
	})
}

// net/http reads at most 10MB of a URL-encoded body, which it holds in memory
// whole, but drops that limit for a body capped already. The cap keeps it when
// the form size limit is larger.
func TestGetFormDataKeepsTheURLEncodedLimitBelowALargerFormSizeLimit(t *testing.T) {
	setFormLimits(t, 32<<20, 32<<20)
	counter := &countingReader{r: strings.NewReader(urlEncodedFields(170, 62<<10))}
	request := httptest.NewRequest(http.MethodPost, "/forms", counter)
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	request.ContentLength = -1

	data, err := GetFormData(request)
	assertRequestTooLarge(t, data, err)
	if counter.read > 10<<20+1 {
		t.Fatalf("read %d bytes of the body; want no more than %d", counter.read, 10<<20+1)
	}
}

type countingReader struct {
	r    io.Reader
	read int64
}

func (c *countingReader) Read(p []byte) (int, error) {
	n, err := c.r.Read(p)
	c.read += int64(n)
	return n, err
}

func setFormLimits(t *testing.T, max, memory int64) {
	t.Helper()
	oldMax, oldMemory := apptest.Config().MaxMultiPartFormSizeBytes, apptest.Config().MultiPartFormSizeBytes
	apptest.Config().MaxMultiPartFormSizeBytes, apptest.Config().MultiPartFormSizeBytes = max, memory
	t.Cleanup(func() {
		apptest.Config().MaxMultiPartFormSizeBytes, apptest.Config().MultiPartFormSizeBytes = oldMax, oldMemory
	})
}

// multipartUpload is a multipart body with a Name field and a file of size
// bytes.
func multipartUpload(t *testing.T, size int) (*bytes.Buffer, string) {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField("Name", "Iridium"); err != nil {
		t.Fatal(err)
	}
	part, err := writer.CreateFormFile("File", "upload.bin")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := part.Write(bytes.Repeat([]byte("x"), size)); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	return &body, writer.FormDataContentType()
}

// urlEncodedFields is a URL-encoded body of count fields of size bytes each,
// every one small enough for the form state's own limits.
func urlEncodedFields(count, size int) string {
	values := make(url.Values, count)
	for i := range count {
		values.Set(fmt.Sprintf("Field%d", i), strings.Repeat("x", size))
	}
	return values.Encode()
}

func removeUploads(t *testing.T, request *http.Request) {
	t.Cleanup(func() {
		if request.MultipartForm != nil {
			_ = request.MultipartForm.RemoveAll()
		}
	})
}

func assertRequestTooLarge(t *testing.T, data *FormData, err error) {
	t.Helper()
	var refusal interface {
		HTTPStatus() int
		TranslationKey() string
	}
	if !errors.As(err, &refusal) || refusal.HTTPStatus() != http.StatusRequestEntityTooLarge || refusal.TranslationKey() != "errors.request_too_large" {
		t.Fatalf("form parsed: %v, error %v; want a 413 refusal of the request's size", data != nil, err)
	}
}
