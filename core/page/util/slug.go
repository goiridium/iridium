package util

// CleanSlug handles cleaning slugs for URLs and identifiers.
// Particularly, it returns the pure path if a user include a
// special directive like {$} for strict root paths.
func CleanSlug(slug string) string {
	if slug == "/{$}" {
		return "/"
	}
	return slug
}
