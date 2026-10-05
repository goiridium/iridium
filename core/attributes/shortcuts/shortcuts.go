package shortcuts

import (
	"encoding/json"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"

	"github.com/iridiumgo/iridium/core/logger"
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
// Cmd, Command, Mod, and Primary use the platform's primary modifier. A
// modifier it doesn't know ("Crtl+S") is left out, and a shortcut without a
// key ("Ctrl+") never matches: both are logged once as a warning.
func NewShortcut(shortcut string) *Shortcut {
	s := &Shortcut{}
	if strings.TrimSpace(shortcut) == "" {
		return s
	}
	parts := strings.Split(strings.ToLower(shortcut), "+")

	for i, part := range parts {
		part = strings.TrimSpace(part)
		if i == len(parts)-1 {
			// Last part is the key
			s.Key = strings.ToUpper(part)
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

	parts = append(parts, s.Key)

	return strings.Join(parts, "")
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
