package fields

// selectHiddenKeys splits the selected keys into the primary hidden input and
// the repeated inputs that follow it. It mirrors the client's key handling so
// the server markup and the Alpine projection agree on every value.
func selectHiddenKeys(keys []string) (primary string, extras []string) {
	seen := make(map[string]struct{}, len(keys))
	for _, key := range keys {
		if key == "" {
			continue
		}
		if _, ok := seen[key]; ok {
			continue
		}
		seen[key] = struct{}{}
		if len(seen) == 1 {
			primary = key
			continue
		}
		extras = append(extras, key)
	}
	return primary, extras
}
