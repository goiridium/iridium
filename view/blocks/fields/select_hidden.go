package fields

import "github.com/a-h/templ"

// selectNameAttributes are the attributes that name a control. A select
// without a label of its own is named by one of them in its Attributes, which
// belongs on the trigger a screen reader reads, not the hidden input.
var selectNameAttributes = []string{"aria-label", "aria-labelledby"}

// selectTriggerName is the trigger's aria-label or aria-labelledby, from the
// select's Attributes, when the select has no label of its own.
func selectTriggerName(label string, attributes templ.Attributes) templ.Attributes {
	name := templ.Attributes{}
	if label != "" {
		return name
	}
	for _, key := range selectNameAttributes {
		if value, ok := attributes[key]; ok {
			name[key] = value
		}
	}
	return name
}

// withoutSelectName is a select's Attributes for its hidden input, without
// the ones that name its trigger.
func withoutSelectName(attributes templ.Attributes) templ.Attributes {
	rest := make(templ.Attributes, len(attributes))
	for key, value := range attributes {
		rest[key] = value
	}
	for _, key := range selectNameAttributes {
		delete(rest, key)
	}
	return rest
}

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
