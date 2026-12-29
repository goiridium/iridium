package rules

import (
	"context"
	"slices"
	"testing"

	"github.com/goiridium/iridium/core/context/ctxkeys"
)

// A file of another type was told "Expects application/pdf,
// application/vnd.openxmlformats-officedocument.wordprocessingml.document".
func TestFileTypesAreNamedByTheirExtensions(t *testing.T) {
	const docx = "application/vnd.openxmlformats-officedocument.wordprocessingml.document"
	for name, tc := range map[string]struct {
		locale string
		types  []string
		want   []string
	}{
		"documents":                {"en", []string{"application/pdf", "application/msword", docx, "text/csv"}, []string{".pdf", ".doc", ".docx", ".csv"}},
		"images":                   {"en", []string{"image/jpeg", "image/png", "image/svg+xml"}, []string{".jpg", ".png", ".svg"}},
		"as an app may write them": {"en", []string{" Application/PDF", "text/plain; charset=utf-8", ".odt"}, []string{".pdf", ".txt", ".odt"}},
		"two types of one name":    {"en", []string{"audio/wav", "audio/x-wav", "audio/mpeg"}, []string{".wav", ".mp3"}},
		"wildcards":                {"en", []string{"image/*", "audio/*", "application/pdf"}, []string{"images", "audio files", ".pdf"}},
		"wildcards in French":      {"fr", []string{"video/*", "text/*"}, []string{"vidéos", "fichiers texte"}},
		"a type without a name":    {"en", []string{"application/x-acme-drawing", "image/png"}, []string{"application/x-acme-drawing", ".png"}},
		"none":                     {"en", nil, nil},
	} {
		ctx := context.WithValue(context.Background(), ctxkeys.Locale, tc.locale)
		if got := FileTypeNames(ctx, tc.types); !slices.Equal(got, tc.want) {
			t.Errorf("%s: %q are named %q, want %q", name, tc.types, got, tc.want)
		}
	}
}
