package repocheck

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// eachView calls check with the path and the source of every templ view.
func eachView(t *testing.T, check func(path, src string)) {
	t.Helper()
	t.Chdir("../..") // the repository root
	err := filepath.WalkDir("view", func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".templ" {
			return err
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		check(path, string(src))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// htmx sends the events that come with an answer from the element that asked,
// or from the document once that element has left the page: a form in a modal
// closed before its save was answered. A view that listens on the body hears
// only the first kind.
func TestNoViewListensOnTheBody(t *testing.T) {
	eachView(t, func(path, src string) {
		for i, line := range strings.Split(src, "\n") {
			if strings.Contains(line, "hx-trigger") && strings.Contains(line, "from:body") {
				t.Errorf("%s:%d listens from:body, which misses the events of a request whose element has left the page: use from:document", path, i+1)
			}
		}
	})
}
