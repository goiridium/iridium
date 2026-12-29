package fields

import (
	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/blocks/bfield"
)

// selectTriggerName names the trigger of a select without a label: as the
// select's Attributes do, or by the field's name. The trigger is what a screen
// reader reads, not the hidden input the other Attributes are on.
func selectTriggerName(s bfield.ISelectBlock) templ.Attributes {
	if s.GetLabel() != "" {
		return nil
	}
	name := templ.Attributes{}
	attributes := s.GetAttributes()
	for _, key := range nameAttributes {
		if value, ok := attributes[key]; ok {
			name[key] = value
		}
	}
	return withName(s, name)
}

// withoutSelectName is a select's Attributes for its hidden input, without
// the ones that name its trigger.
func withoutSelectName(attributes templ.Attributes) templ.Attributes {
	rest := make(templ.Attributes, len(attributes))
	for key, value := range attributes {
		rest[key] = value
	}
	for _, key := range nameAttributes {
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
