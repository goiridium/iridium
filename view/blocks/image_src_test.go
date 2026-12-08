package blocks

import (
	"testing"

	"github.com/a-h/templ"
)

// templ v0.3.1100+ refuses data: and blob: URLs in any src, which blanked
// inline images (avatars, display images, image columns). An image keeps
// them; a script URL is still refused.
func TestImageSrcKeepsImageURLsAndRefusesScript(t *testing.T) {
	cases := map[string]templ.SafeURL{
		"data:image/svg+xml;base64,PHN2Zy8+": "data:image/svg+xml;base64,PHN2Zy8+",
		"DATA:image/png;base64,AAAA":         "DATA:image/png;base64,AAAA",
		"blob:http://localhost/1234":         "blob:http://localhost/1234",
		"/storage/logo.png":                  "/storage/logo.png",
		"https://example.com/a.png":          "https://example.com/a.png",
		"javascript:alert(1)":                templ.FailedSanitizationURL,
		"data:text/html,<script>":            templ.FailedSanitizationURL,
	}
	for in, want := range cases {
		if got := ImageSrc(in); got != want {
			t.Errorf("ImageSrc(%q) = %q, want %q", in, got, want)
		}
	}
}
