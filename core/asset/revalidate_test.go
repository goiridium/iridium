package asset

import (
	"embed"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

//go:embed testdata/embedded.css
var embeddedTestAssets embed.FS

// A file in an embed.FS has no modification time, so there was no
// Last-Modified or ETag to revalidate against: with "no-cache" outside
// production, and after the hour of "max-age" in production, every page load
// downloaded every registered asset again. Such a file now carries an ETag
// from its content, and a request that already has it gets a 304.
func TestEmbeddedAssetsCanBeRevalidated(t *testing.T) {
	for name, source := range map[string]struct {
		fsys fs.FS
		path string
	}{
		"embed.FS":   {embeddedTestAssets, "testdata/embedded.css"},
		"fstest.Map": {fstest.MapFS{"app.css": &fstest.MapFile{Data: []byte("body{}")}}, "app.css"},
	} {
		t.Run(name, func(t *testing.T) {
			first := httptest.NewRecorder()
			streamFile(first, httptest.NewRequest(http.MethodGet, "/asset.css", nil), source.fsys, source.path, "", nil)
			tag := first.Header().Get("ETag")
			if first.Code != http.StatusOK || tag == "" {
				t.Fatalf("status %d, ETag %q; want 200 with an ETag", first.Code, tag)
			}

			again := httptest.NewRecorder()
			request := httptest.NewRequest(http.MethodGet, "/asset.css", nil)
			request.Header.Set("If-None-Match", tag)
			streamFile(again, request, source.fsys, source.path, "", nil)
			if again.Code != http.StatusNotModified || again.Body.Len() != 0 {
				t.Fatalf("revalidation: status %d with %d bytes; want 304 and no body", again.Code, again.Body.Len())
			}
		})
	}

	changed := httptest.NewRecorder()
	streamFile(changed, httptest.NewRequest(http.MethodGet, "/asset.css", nil), fstest.MapFS{"app.css": &fstest.MapFile{Data: []byte("body{color:red}")}}, "app.css", "", nil)
	original := httptest.NewRecorder()
	streamFile(original, httptest.NewRequest(http.MethodGet, "/asset.css", nil), fstest.MapFS{"app.css": &fstest.MapFile{Data: []byte("body{}")}}, "app.css", "", nil)
	if changed.Header().Get("ETag") == original.Header().Get("ETag") {
		t.Fatal("different content has the same ETag")
	}
}

// changingFS is a comparable file system whose content can change, unlike
// an embed.FS.
type changingFS struct{ files *fstest.MapFS }

func (c changingFS) Open(name string) (fs.File, error) { return c.files.Open(name) }

// Only an embed.FS can't change while the program runs; another file system
// without modification times gets a tag from its current content, or a
// browser would be told its stale copy is current.
func TestAChangedFileGetsANewETag(t *testing.T) {
	files := fstest.MapFS{"app.css": &fstest.MapFile{Data: []byte("body{}")}}
	fsys := changingFS{files: &files}
	first := httptest.NewRecorder()
	streamFile(first, httptest.NewRequest(http.MethodGet, "/asset.css", nil), fsys, "app.css", "", nil)

	files["app.css"] = &fstest.MapFile{Data: []byte("body{color:red}")}
	request := httptest.NewRequest(http.MethodGet, "/asset.css", nil)
	request.Header.Set("If-None-Match", first.Header().Get("ETag"))
	second := httptest.NewRecorder()
	streamFile(second, request, fsys, "app.css", "", nil)
	if second.Code != http.StatusOK || second.Body.String() != "body{color:red}" {
		t.Fatalf("after the file changed: status %d, body %q; want 200 with the new content", second.Code, second.Body.String())
	}
}
