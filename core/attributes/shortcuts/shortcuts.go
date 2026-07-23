package shortcuts

import (
	"encoding/json"
	"fmt"
	"strings"
)

type Platform string

const (
	PlatformApple Platform = "apple"
	PlatformOther Platform = "other"
)

// Shortcut represents a keyboard shortcut with modifiers and a key.
type Shortcut struct {
	Primary bool
	Ctrl    bool
	Alt     bool
	Shift   bool
	Meta    bool
	Key     string
}

// NewShortcut creates a shortcut from a string like "Ctrl+K" or "Cmd+Shift+P".
// Cmd, Command, Mod, and Primary use the platform's primary modifier.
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
			case "cmd", "command", "mod", "primary":
				s.Primary = true
			case "ctrl", "control":
				s.Ctrl = true
			case "alt", "option", "opt":
				s.Alt = true
			case "shift":
				s.Shift = true
			case "meta", "win", "windows":
				s.Meta = true
			}
		}
	}

	return s
}

// ToDisplayString returns a user-friendly display string for the given platform.
func (s *Shortcut) ToDisplayString(platform Platform) string {
	var parts []string
	applePlatform := platform == PlatformApple

	if s.Primary {
		if applePlatform {
			parts = append(parts, "⌘")
		} else {
			parts = append(parts, "Ctrl+")
		}
	}
	if s.Meta {
		if applePlatform {
			parts = append(parts, "⌘")
		} else {
			parts = append(parts, "Win+")
		}
	}
	if s.Ctrl {
		if applePlatform {
			parts = append(parts, "⌃")
		} else {
			parts = append(parts, "Ctrl+")
		}
	}
	if s.Alt {
		if applePlatform {
			parts = append(parts, "⌥")
		} else {
			parts = append(parts, "Alt+")
		}
	}
	if s.Shift {
		if applePlatform {
			parts = append(parts, "⇧")
		} else {
			parts = append(parts, "Shift+")
		}
	}

	parts = append(parts, s.Key)

	return strings.Join(parts, "")
}

// ToJavaScript generates the JavaScript event listener code
func (s *Shortcut) ToJavaScript(refName string) string {
	var conditions []string

	if s.Primary {
		conditions = append(conditions, "(/mac|iphone|ipad|ipod/i.test(navigator.userAgentData?.platform || navigator.platform) ? e.metaKey : e.ctrlKey)")
	}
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
	return fmt.Sprintf(`{ primary: %t, meta: %t, ctrl: %t, alt: %t, shift: %t, key: %s }`,
		s.Primary, s.Meta, s.Ctrl, s.Alt, s.Shift, jsString(strings.ToLower(s.Key)))
}

func jsString(value string) string {
	encoded, err := json.Marshal(value)
	if err != nil {
		return `""`
	}
	return string(encoded)
}
