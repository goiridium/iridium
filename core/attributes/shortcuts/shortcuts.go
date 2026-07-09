package shortcuts

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Shortcut represents a keyboard shortcut with modifiers and a key.
type Shortcut struct {
	Ctrl  bool
	Alt   bool
	Shift bool
	Meta  bool // Cmd on Mac, Win on Windows
	Key   string
}

// NewShortcut creates a shortcut from a string like "Ctrl+K", "Cmd+Shift+P", etc.
func NewShortcut(shortcut string) *Shortcut {
	s := &Shortcut{}
	parts := strings.Split(strings.ToLower(shortcut), "+")

	for i, part := range parts {
		part = strings.TrimSpace(part)
		if i == len(parts)-1 {
			// Last part is the key
			s.Key = strings.ToUpper(part)
		} else {
			// Modifiers
			switch part {
			case "ctrl", "control":
				s.Ctrl = true
			case "alt", "option", "opt":
				s.Alt = true
			case "shift":
				s.Shift = true
			case "cmd", "command", "meta", "win", "windows":
				s.Meta = true
			}
		}
	}

	return s
}

// ToDisplayString returns a user-friendly display string that shows the correct
// modifier for the user's platform (e.g., "⌘K" on Mac, "Ctrl+K" on Windows)
func (s *Shortcut) ToDisplayString() string {
	var parts []string

	// We'll use Unicode symbols for a cleaner look
	if s.Meta {
		parts = append(parts, "⌘") // Cmd symbol (Mac) / Win symbol
	}
	if s.Ctrl {
		parts = append(parts, "^")
	}
	if s.Alt {
		parts = append(parts, "⌥")
	}
	if s.Shift {
		parts = append(parts, "⇧")
	}

	parts = append(parts, s.Key)

	return strings.Join(parts, "")
}

// ToJavaScript generates the JavaScript event listener code
func (s *Shortcut) ToJavaScript(refName string) string {
	var conditions []string

	if s.Meta {
		conditions = append(conditions, "e.metaKey")
	}
	if s.Ctrl {
		conditions = append(conditions, "e.ctrlKey")
	}
	if s.Alt {
		conditions = append(conditions, "e.altKey")
	}
	if s.Shift {
		conditions = append(conditions, "e.shiftKey")
	}

	// Only one key check
	conditions = append(conditions, fmt.Sprintf("e.key.toLowerCase() === %s", jsString(strings.ToLower(s.Key))))
	conditions = append(conditions, "!e.repeat")

	return fmt.Sprintf(`
		if (!window._iridiumShortcuts) window._iridiumShortcuts = {};
		if (!window._iridiumShortcuts[%s]) {
			window._iridiumShortcuts[%s] = true;
			window.addEventListener('keydown', (e) => {
				if (%s) {
					e.preventDefault();
					$refs[%s]?.click();
				}
			});
		}
	`, jsString(refName), jsString(refName), strings.Join(conditions, " && "), jsString(refName))
}

func (s *Shortcut) ToAlpineDirective() string {
	return fmt.Sprintf(`{ meta: %t, ctrl: %t, alt: %t, shift: %t, key: %s }`,
		s.Meta, s.Ctrl, s.Alt, s.Shift, jsString(strings.ToLower(s.Key)))
}

func jsString(value string) string {
	encoded, err := json.Marshal(value)
	if err != nil {
		return `""`
	}
	return string(encoded)
}
