package shortcuts

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"unicode/utf8"

	"github.com/goiridium/iridium/core/logger"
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
// Cmd, Command, Mod, and Primary use the platform's primary modifier. The key
// is a character or a key's name as browsers give it (Enter, ArrowUp, F2), or
// one of its short names (Esc, Up, Del, PgDn; see keyNames); Space and Plus
// name those two keys, as does a trailing "++" for Plus. A modifier it doesn't
// know ("Crtl+S") is left out, and a shortcut without a key ("Ctrl+") never
// matches: both are logged once as a warning.
func NewShortcut(shortcut string) *Shortcut {
	s := &Shortcut{}
	if strings.TrimSpace(shortcut) == "" {
		return s
	}
	parts := strings.Split(strings.ToLower(shortcut), "+")
	// The plus key can't follow a "+" without being split on, so "Ctrl++"
	// (or "+" alone) ends in two empty parts.
	if n := len(parts); n >= 2 && strings.TrimSpace(parts[n-1]) == "" && strings.TrimSpace(parts[n-2]) == "" {
		parts = append(parts[:n-2], "+")
	}

	for i, part := range parts {
		part = strings.TrimSpace(part)
		if i == len(parts)-1 {
			// Last part is the key
			s.Key = strings.ToUpper(part)
			if name, ok := keyNames[s.Key]; ok {
				s.Key = name
			}
			continue
		}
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
		default:
			warnOnce(shortcut, "keyboard shortcut %q: unknown modifier %q is left out", shortcut, part)
		}
	}
	if s.Key == "" {
		warnOnce(shortcut, "keyboard shortcut %q has no key and never matches", shortcut)
	}
	return s
}

// keyNames are the short names a key can be written with, and the browser's
// name for it, which is what a key press is compared with.
var keyNames = map[string]string{
	"ESC":    "ESCAPE",
	"UP":     "ARROWUP",
	"DOWN":   "ARROWDOWN",
	"LEFT":   "ARROWLEFT",
	"RIGHT":  "ARROWRIGHT",
	"DEL":    "DELETE",
	"INS":    "INSERT",
	"RETURN": "ENTER",
	"PGUP":   "PAGEUP",
	"PGDN":   "PAGEDOWN",
}

// warned holds the shortcuts already warned about: ShortcutFn builds its
// shortcut on every request. It stops growing at maxWarned shortcuts.
var (
	warned      sync.Map
	warnedCount atomic.Int32
)

const maxWarned = 256

func warnOnce(shortcut string, message string, args ...any) {
	if warnedCount.Load() >= maxWarned {
		return
	}
	if _, seen := warned.LoadOrStore(shortcut, struct{}{}); seen {
		return
	}
	warnedCount.Add(1)
	logger.Warn(message, args...)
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

	parts = append(parts, displayKey(s.Key))

	return strings.Join(parts, "")
}

// keyLabels are how a hint shows the keys the browser names in words. The
// script's shortcutDisplay keeps the same list.
var keyLabels = map[string]string{
	"ARROWUP":    "↑",
	"ARROWDOWN":  "↓",
	"ARROWLEFT":  "←",
	"ARROWRIGHT": "→",
	"SPACE":      "Space",
	"PLUS":       "+",
	"ESCAPE":     "Esc",
	"ENTER":      "Enter",
	"TAB":        "Tab",
	"BACKSPACE":  "Backspace",
	"DELETE":     "Delete",
	"INSERT":     "Insert",
	"HOME":       "Home",
	"END":        "End",
	"PAGEUP":     "Page Up",
	"PAGEDOWN":   "Page Down",
}

// displayKey shows a character in capitals and a key named in words as a
// keyboard labels it: Space, Enter, ↑, F5.
func displayKey(key string) string {
	if label, ok := keyLabels[strings.ToUpper(key)]; ok {
		return label
	}
	if utf8.RuneCountInString(key) <= 1 {
		return strings.ToUpper(key)
	}
	_, size := utf8.DecodeRuneInString(key)
	return strings.ToUpper(key[:size]) + strings.ToLower(key[size:])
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
