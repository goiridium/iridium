package repocheck

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/a-h/templ/parser/v2"
	"github.com/a-h/templ/parser/v2/visitor"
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

// A button without a type sends the form it is in, and an app can put any
// view in a form.
func TestEveryButtonHasAType(t *testing.T) {
	eachView(t, func(path, src string) {
		file, err := parser.ParseString(src)
		if err != nil {
			t.Fatalf("parse %s: %v", path, err)
		}
		buttons := visitor.New()
		visitElement := buttons.Element
		buttons.Element = func(element *parser.Element) error {
			if element.Name == "button" && !hasAttribute(element.Attributes, "type") {
				t.Errorf(`%s:%d has a button without a type, which sends the form it is in: give it type="button"`, path, element.NameRange.From.Line+1)
			}
			return visitElement(element)
		}
		if err := file.Visit(buttons); err != nil {
			t.Fatalf("read %s: %v", path, err)
		}
	})
}

// hasAttribute reports whether an element is written with the attribute,
// always or under a condition.
func hasAttribute(attributes []parser.Attribute, name string) bool {
	for _, attribute := range attributes {
		switch attribute := attribute.(type) {
		case *parser.ConstantAttribute:
			if attribute.Key.String() == name {
				return true
			}
		case *parser.ExpressionAttribute:
			if attribute.Key.String() == name {
				return true
			}
		case *parser.ConditionalAttribute:
			if hasAttribute(attribute.Then, name) || hasAttribute(attribute.Else, name) {
				return true
			}
		}
	}
	return false
}
