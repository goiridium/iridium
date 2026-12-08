package blocks

import (
	"strings"

	"github.com/a-h/templ"
)

// ImageSrc is the value for an <img src>. templ sanitizes every src with
// templ.URL, which refuses data: and blob: URLs; an image may be either (an
// inline avatar, a generated thumbnail), and an <img> never runs script from
// them, so data:image/ and blob: URLs are kept. Anything else goes through
// templ.URL, so a javascript: URL is still refused.
func ImageSrc(src string) templ.SafeURL {
	lower := strings.ToLower(strings.TrimSpace(src))
	if strings.HasPrefix(lower, "data:image/") || strings.HasPrefix(lower, "blob:") {
		return templ.SafeURL(src)
	}
	return templ.URL(src)
}
