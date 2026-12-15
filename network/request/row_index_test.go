package request_test

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/goiridium/iridium/internal/apptest"
	"github.com/goiridium/iridium/network/request"
)

// A row action read its row index with FormValue, which parses a multipart
// body with no limit on the file parts it spills to temporary files. RowIndex
// now stops reading at the form size limit, and a longer body carries no row
// index.
func TestRowIndexStopsReadingAtTheFormSizeLimit(t *testing.T) {
	const limit = 64 << 10
	oldMax, oldMemory := apptest.Config().MaxMultiPartFormSizeBytes, apptest.Config().MultiPartFormSizeBytes
	apptest.Config().MaxMultiPartFormSizeBytes, apptest.Config().MultiPartFormSizeBytes = limit, 8<<10
	t.Cleanup(func() {
		apptest.Config().MaxMultiPartFormSizeBytes, apptest.Config().MultiPartFormSizeBytes = oldMax, oldMemory
	})

	for name, tc := range map[string]struct {
		padding int
		want    int
	}{
		"within the limit": {padding: 1 << 10, want: 3},
		"past the limit":   {padding: 1 << 20, want: 0},
	} {
		t.Run(name, func(t *testing.T) {
			var body bytes.Buffer
			writer := multipart.NewWriter(&body)
			if err := writer.WriteField(request.RowIndexParam, "3"); err != nil {
				t.Fatal(err)
			}
			part, err := writer.CreateFormFile("padding", "padding.bin")
			if err != nil {
				t.Fatal(err)
			}
			if _, err := part.Write(bytes.Repeat([]byte("x"), tc.padding)); err != nil {
				t.Fatal(err)
			}
			if err := writer.Close(); err != nil {
				t.Fatal(err)
			}
			counter := &countingBody{r: &body}
			r := httptest.NewRequest(http.MethodPost, "/rows/1/action", counter)
			r.Header.Set("Content-Type", writer.FormDataContentType())
			r.ContentLength = -1
			t.Cleanup(func() {
				if r.MultipartForm != nil {
					_ = r.MultipartForm.RemoveAll()
				}
			})

			if got := request.RowIndex(r); got != tc.want {
				t.Fatalf("RowIndex = %d; want %d", got, tc.want)
			}
			if counter.read > limit+1 {
				t.Fatalf("read %d bytes of the body; want no more than %d", counter.read, limit+1)
			}
		})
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
