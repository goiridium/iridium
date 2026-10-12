package blocks

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// userAttributes are the spreads that carry an app's Attributes(...).
var userAttributes = regexp.MustCompile(`GetAttributes\(\)|AttributesMap\b|\.Attributes\b|ComponentAttributeMap\b|AttributesObj\b|\battributes\b`)

// Templates gave elements a class (or an x-data) of their own and spread the
// app's attributes beside it, so an element rendered two class attributes
// and the browser ignored the app's. Every element that spreads the app's
// attributes merges its class with them (MergeClass) and drops an x-data it
// renders itself (WithoutOwnAttribute).
func TestTemplatesMergeTheAppsAttributesWithTheirOwn(t *testing.T) {
	files, err := filepath.Glob("../**/*.templ")
	if err != nil {
		t.Fatal(err)
	}
	more, _ := filepath.Glob("../*/*/*/*.templ")
	files = append(files, more...)
	more, _ = filepath.Glob("../*/*/*/*/*.templ")
	files = append(files, more...)
	seen := map[string]bool{}
	checked := 0
	for _, file := range files {
		if seen[file] {
			continue
		}
		seen[file] = true
		source, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		for _, tag := range openTags(string(source)) {
			spreads := regexp.MustCompile(`\{[^{}]*\.\.\.\s*\}`).FindAllString(tag.text, -1)
			for _, spread := range spreads {
				if !userAttributes.MatchString(spread) || strings.Contains(spread, "WithoutOwnAttribute") {
					continue
				}
				checked++
				if regexp.MustCompile(`(^|\s)class\s*=`).MatchString(tag.text) {
					t.Errorf("%s:%d: <%s> has a class of its own beside %s; merge them with blocks.MergeClass", file, tag.line, tag.name, strings.TrimSpace(spread))
				}
				if regexp.MustCompile(`(^|\s)x-data\s*=`).MatchString(tag.text) {
					t.Errorf("%s:%d: <%s> has an x-data of its own beside %s; drop the app's with blocks.WithoutOwnAttribute", file, tag.line, tag.name, strings.TrimSpace(spread))
				}
			}
		}
	}
	if checked == 0 {
		t.Fatal("no template spreads an app's attributes: the scan found nothing to check")
	}
}

type openTag struct {
	name string
	text string
	line int
}

// openTags returns the element open tags in a templ source, reading over
// templ expressions in braces and quoted attribute values.
func openTags(source string) []openTag {
	var tags []openTag
	start := regexp.MustCompile(`<([a-zA-Z][a-zA-Z0-9-]*)\b`)
	for i := 0; ; {
		match := start.FindStringSubmatchIndex(source[i:])
		if match == nil {
			return tags
		}
		begin := i + match[0]
		j, depth := i+match[1], 0
		var quote byte
		for ; j < len(source); j++ {
			c := source[j]
			switch {
			case quote != 0:
				if c == quote {
					quote = 0
				}
			case (c == '"' || c == '\'') && depth == 0:
				quote = c
			case c == '{':
				depth++
			case c == '}':
				depth--
			case c == '>' && depth == 0:
				goto done
			}
		}
	done:
		end := min(j+1, len(source))
		tags = append(tags, openTag{
			name: source[i+match[2] : i+match[3]],
			text: source[begin:end],
			line: strings.Count(source[:begin], "\n") + 1,
		})
		i = i + match[1]
	}
}
