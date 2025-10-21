package shortcuts

import (
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/core/attributes/shortcuts"
)

type Shortcut shortcuts.Shortcut

func NewShortcut(input string) *shortcuts.Shortcut {
	return shortcuts.NewShortcut(input)
}

func TestNewShortcut(t *testing.T) {
	tests := []struct {
		name      string
		input     string
		wantCtrl  bool
		wantAlt   bool
		wantShift bool
		wantMeta  bool
		wantKey   string
	}{
		{
			name:     "Simple Ctrl+K",
			input:    "Ctrl+K",
			wantCtrl: true,
			wantKey:  "K",
		},
		{
			name:     "Cmd+K",
			input:    "Cmd+K",
			wantMeta: true,
			wantKey:  "K",
		},
		{
			name:      "Cmd+Shift+P",
			input:     "Cmd+Shift+P",
			wantMeta:  true,
			wantShift: true,
			wantKey:   "P",
		},
		{
			name:     "Ctrl+Alt+Delete",
			input:    "Ctrl+Alt+Delete",
			wantCtrl: true,
			wantAlt:  true,
			wantKey:  "DELETE",
		},
		{
			name:      "Case insensitive input",
			input:     "ctrl+shift+f",
			wantCtrl:  true,
			wantShift: true,
			wantKey:   "F",
		},
		{
			name:    "Alt synonym (Option)",
			input:   "Option+T",
			wantAlt: true,
			wantKey: "T",
		},
		{
			name:     "Meta synonym (Command)",
			input:    "Command+S",
			wantMeta: true,
			wantKey:  "S",
		},
		{
			name:     "Windows key",
			input:    "Win+L",
			wantMeta: true,
			wantKey:  "L",
		},
		{
			name:      "All modifiers",
			input:     "Ctrl+Alt+Shift+Meta+X",
			wantCtrl:  true,
			wantAlt:   true,
			wantShift: true,
			wantMeta:  true,
			wantKey:   "X",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewShortcut(tt.input)

			if s.Ctrl != tt.wantCtrl {
				t.Errorf("Ctrl = %v, want %v", s.Ctrl, tt.wantCtrl)
			}
			if s.Alt != tt.wantAlt {
				t.Errorf("Alt = %v, want %v", s.Alt, tt.wantAlt)
			}
			if s.Shift != tt.wantShift {
				t.Errorf("Shift = %v, want %v", s.Shift, tt.wantShift)
			}
			if s.Meta != tt.wantMeta {
				t.Errorf("Meta = %v, want %v", s.Meta, tt.wantMeta)
			}
			if s.Key != tt.wantKey {
				t.Errorf("Key = %q, want %q", s.Key, tt.wantKey)
			}
		})
	}
}

func TestShortcut_ToDisplayString(t *testing.T) {
	tests := []struct {
		name     string
		shortcut *Shortcut
		want     string
	}{
		{
			name: "Cmd+K shows command symbol",
			shortcut: &Shortcut{
				Meta: true,
				Key:  "K",
			},
			want: "⌘+K",
		},
		{
			name: "Ctrl+S",
			shortcut: &Shortcut{
				Ctrl: true,
				Key:  "S",
			},
			want: "Ctrl+S",
		},
		{
			name: "Cmd+Shift+P",
			shortcut: &Shortcut{
				Meta:  true,
				Shift: true,
				Key:   "P",
			},
			want: "⌘+Shift+P",
		},
		{
			name: "Ctrl+Alt+Delete",
			shortcut: &Shortcut{
				Ctrl: true,
				Alt:  true,
				Key:  "DELETE",
			},
			want: "Ctrl+Alt+DELETE",
		},
		{
			name: "All modifiers",
			shortcut: &Shortcut{
				Meta:  true,
				Ctrl:  true,
				Alt:   true,
				Shift: true,
				Key:   "X",
			},
			want: "⌘+Ctrl+Alt+Shift+X",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.shortcut.ToDisplayString()
			if got != tt.want {
				t.Errorf("ToDisplayString() = %q, want %q", got, tt.want)
			}
		})
	}
}

func TestShortcut_ToJavaScript(t *testing.T) {
	tests := []struct {
		name         string
		shortcut     *Shortcut
		refName      string
		wantContains []string
	}{
		{
			name: "Cmd+K generates metaKey check",
			shortcut: &Shortcut{
				Meta: true,
				Key:  "K",
			},
			refName: "myButton",
			wantContains: []string{
				"e.metaKey",
				"e.key.toLowerCase() === 'k'",
				"e.preventDefault()",
				"$refs['myButton']?.click()",
			},
		},
		{
			name: "Ctrl+S generates ctrlKey check",
			shortcut: &Shortcut{
				Ctrl: true,
				Key:  "S",
			},
			refName: "saveButton",
			wantContains: []string{
				"e.ctrlKey",
				"e.key.toLowerCase() === 's'",
				"$refs['saveButton']?.click()",
			},
		},
		{
			name: "Ctrl+Shift+F generates multiple checks",
			shortcut: &Shortcut{
				Ctrl:  true,
				Shift: true,
				Key:   "F",
			},
			refName: "searchButton",
			wantContains: []string{
				"e.ctrlKey",
				"e.shiftKey",
				"e.key.toLowerCase() === 'f'",
				"&&", // Check that conditions are AND-ed together
			},
		},
		{
			name: "Alt+T generates altKey check",
			shortcut: &Shortcut{
				Alt: true,
				Key: "T",
			},
			refName: "testButton",
			wantContains: []string{
				"e.altKey",
				"e.key.toLowerCase() === 't'",
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.shortcut.ToJavaScript(tt.refName)

			for _, want := range tt.wantContains {
				if !strings.Contains(got, want) {
					t.Errorf("ToJavaScript() missing expected string %q\nGot:\n%s", want, got)
				}
			}

			// Verify it's valid JavaScript structure
			if !strings.Contains(got, "window.addEventListener('keydown'") {
				t.Error("ToJavaScript() should contain event listener setup")
			}
			if !strings.Contains(got, "if (") {
				t.Error("ToJavaScript() should contain conditional check")
			}
		})
	}
}

func TestShortcut_ToJavaScript_ConditionOrder(t *testing.T) {
	// Test that conditions are properly AND-ed together
	shortcut := &Shortcut{
		Ctrl:  true,
		Shift: true,
		Alt:   true,
		Meta:  true,
		Key:   "X",
	}

	js := shortcut.ToJavaScript("testRef")

	// Count the number of && operators (should be 4 for 5 conditions)
	andCount := strings.Count(js, "&&")
	if andCount != 4 {
		t.Errorf("Expected 4 '&&' operators for 5 conditions, got %d", andCount)
	}

	// Verify all conditions are present
	conditions := []string{
		"e.metaKey",
		"e.ctrlKey",
		"e.altKey",
		"e.shiftKey",
		"e.key.toLowerCase() === 'x'",
	}

	for _, cond := range conditions {
		if !strings.Contains(js, cond) {
			t.Errorf("Missing condition: %s", cond)
		}
	}
}

func TestNewShortcut_EdgeCases(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		wantKey string
	}{
		{
			name:    "Single key without modifiers",
			input:   "K",
			wantKey: "K",
		},
		{
			name:    "Extra spaces",
			input:   "Ctrl + K",
			wantKey: "K",
		},
		{
			name:    "Mixed case",
			input:   "CTRL+shift+k",
			wantKey: "K",
		},
		{
			name:    "Special key names",
			input:   "Ctrl+Enter",
			wantKey: "ENTER",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewShortcut(tt.input)
			if s.Key != tt.wantKey {
				t.Errorf("Key = %q, want %q", s.Key, tt.wantKey)
			}
		})
	}
}

// Benchmark tests
func BenchmarkNewShortcut(b *testing.B) {
	for i := 0; i < b.N; i++ {
		NewShortcut("Ctrl+Shift+K")
	}
}

func BenchmarkToDisplayString(b *testing.B) {
	s := NewShortcut("Cmd+Shift+P")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.ToDisplayString()
	}
}

func BenchmarkToJavaScript(b *testing.B) {
	s := NewShortcut("Ctrl+Alt+Delete")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.ToJavaScript("testRef")
	}
}
