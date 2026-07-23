package shortcuts

import (
	"strings"
	"testing"
)

func TestNewShortcut(t *testing.T) {
	tests := []struct {
		name        string
		input       string
		wantPrimary bool
		wantCtrl    bool
		wantAlt     bool
		wantShift   bool
		wantMeta    bool
		wantKey     string
	}{
		{
			name:     "Simple Ctrl+K",
			input:    "Ctrl+K",
			wantCtrl: true,
			wantKey:  "K",
		},
		{
			name:        "Cmd+K",
			input:       "Cmd+K",
			wantPrimary: true,
			wantKey:     "K",
		},
		{
			name:        "Cmd+Shift+P",
			input:       "Cmd+Shift+P",
			wantPrimary: true,
			wantShift:   true,
			wantKey:     "P",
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
			name:    "Alt synonym (Opt)",
			input:   "Opt+Y",
			wantAlt: true,
			wantKey: "Y",
		},
		{
			name:        "Primary synonym (Command)",
			input:       "Command+S",
			wantPrimary: true,
			wantKey:     "S",
		},
		{
			name:        "Primary keyword",
			input:       "Primary+P",
			wantPrimary: true,
			wantKey:     "P",
		},
		{
			name:        "Mod keyword",
			input:       "Mod+M",
			wantPrimary: true,
			wantKey:     "M",
		},
		{
			name:     "Windows key",
			input:    "Win+L",
			wantMeta: true,
			wantKey:  "L",
		},
		{
			name:     "Windows synonym",
			input:    "Windows+R",
			wantMeta: true,
			wantKey:  "R",
		},
		{
			name:     "Meta keyword",
			input:    "Meta+M",
			wantMeta: true,
			wantKey:  "M",
		},
		{
			name:     "Control synonym",
			input:    "Control+C",
			wantCtrl: true,
			wantKey:  "C",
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
		{
			name:    "Single key without modifiers",
			input:   "K",
			wantKey: "K",
		},
		{
			name:     "Extra spaces",
			input:    "Ctrl + K",
			wantCtrl: true,
			wantKey:  "K",
		},
		{
			name:      "Mixed case modifiers",
			input:     "CTRL+shift+k",
			wantCtrl:  true,
			wantShift: true,
			wantKey:   "K",
		},
		{
			name:     "Special key names",
			input:    "Ctrl+Enter",
			wantCtrl: true,
			wantKey:  "ENTER",
		},
		{
			name:      "Function key",
			input:     "Shift+F5",
			wantShift: true,
			wantKey:   "F5",
		},
		{
			name:     "Arrow key",
			input:    "Ctrl+ArrowDown",
			wantCtrl: true,
			wantKey:  "ARROWDOWN",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := NewShortcut(tt.input)

			if s.Primary != tt.wantPrimary {
				t.Errorf("Primary = %v, want %v", s.Primary, tt.wantPrimary)
			}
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
		platform Platform
		want     string
	}{
		{
			name: "primary shortcut on Apple",
			shortcut: &Shortcut{
				Primary: true,
				Key:     "K",
			},
			platform: PlatformApple,
			want:     "⌘K",
		},
		{
			name: "primary shortcut on Windows",
			shortcut: &Shortcut{
				Primary: true,
				Key:     "K",
			},
			want: "Ctrl+K",
		},
		{
			name: "explicit Ctrl on Apple",
			shortcut: &Shortcut{
				Ctrl: true,
				Key:  "S",
			},
			platform: PlatformApple,
			want:     "⌃S",
		},
		{
			name: "primary and Shift on Apple",
			shortcut: &Shortcut{
				Primary: true,
				Shift:   true,
				Key:     "P",
			},
			platform: PlatformApple,
			want:     "⌘⇧P",
		},
		{
			name: "Ctrl and Alt on Windows",
			shortcut: &Shortcut{
				Ctrl: true,
				Alt:  true,
				Key:  "DELETE",
			},
			want: "Ctrl+Alt+DELETE",
		},
		{
			name: "all explicit modifiers on Apple",
			shortcut: &Shortcut{
				Meta:  true,
				Ctrl:  true,
				Alt:   true,
				Shift: true,
				Key:   "X",
			},
			platform: PlatformApple,
			want:     "⌘⌃⌥⇧X",
		},
		{
			name: "all explicit modifiers on Windows",
			shortcut: &Shortcut{
				Meta:  true,
				Ctrl:  true,
				Alt:   true,
				Shift: true,
				Key:   "X",
			},
			want: "Win+Ctrl+Alt+Shift+X",
		},
		{
			name: "Alt on Apple",
			shortcut: &Shortcut{
				Alt: true,
				Key: "TAB",
			},
			platform: PlatformApple,
			want:     "⌥TAB",
		},
		{
			name: "Just a key",
			shortcut: &Shortcut{
				Key: "ESCAPE",
			},
			want: "ESCAPE",
		},
		{
			name: "Ctrl and Shift on Apple",
			shortcut: &Shortcut{
				Ctrl:  true,
				Shift: true,
				Key:   "N",
			},
			platform: PlatformApple,
			want:     "⌃⇧N",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.shortcut.ToDisplayString(tt.platform)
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
			name: "Primary+K generates a platform-specific modifier check",
			shortcut: &Shortcut{
				Primary: true,
				Key:     "K",
			},
			refName: "myButton",
			wantContains: []string{
				"navigator.userAgentData?.platform",
				"e.metaKey",
				"e.ctrlKey",
				`e.key.toLowerCase() === "k"`,
				"!e.repeat",
				"e.preventDefault()",
				`$refs["myButton"]?.click()`,
				"window._iridiumShortcuts",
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
				`e.key.toLowerCase() === "s"`,
				`$refs["saveButton"]?.click()`,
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
				`e.key.toLowerCase() === "f"`,
				"&&",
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
				`e.key.toLowerCase() === "t"`,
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
	shortcut := &Shortcut{
		Ctrl:  true,
		Shift: true,
		Alt:   true,
		Meta:  true,
		Key:   "X",
	}

	js := shortcut.ToJavaScript("testRef")

	// Count the number of && operators (should be 5 for 6 conditions including !e.repeat)
	andCount := strings.Count(js, " && ")
	if andCount != 5 {
		t.Errorf("Expected 5 '&&' operators for 6 conditions, got %d", andCount)
	}

	// Verify all conditions are present
	conditions := []string{
		"e.metaKey",
		"e.ctrlKey",
		"e.altKey",
		"e.shiftKey",
		`e.key.toLowerCase() === "x"`,
		"!e.repeat",
	}

	for _, cond := range conditions {
		if !strings.Contains(js, cond) {
			t.Errorf("Missing condition: %s", cond)
		}
	}
}

func TestShortcut_ToJavaScript_PreventsDuplicateListeners(t *testing.T) {
	shortcut := &Shortcut{
		Ctrl: true,
		Key:  "K",
	}
	refName := "uniqueButton"

	js := shortcut.ToJavaScript(refName)

	// Check that it uses the global registry to prevent duplicates
	if !strings.Contains(js, "if (!window._iridiumShortcuts)") {
		t.Error("ToJavaScript() should initialize global shortcuts registry")
	}
	if !strings.Contains(js, `if (!window._iridiumShortcuts["`+refName+`"])`) {
		t.Error("ToJavaScript() should check if shortcut already registered")
	}
	if !strings.Contains(js, `window._iridiumShortcuts["`+refName+`"] = true`) {
		t.Error("ToJavaScript() should mark shortcut as registered")
	}
}

func TestShortcut_ToJavaScript_EscapesStringLiterals(t *testing.T) {
	shortcut := &Shortcut{
		Key: `K'"];alert(1)//`,
	}

	js := shortcut.ToJavaScript(`button'"];alert(1)//`)

	if strings.Contains(js, `$refs['button'`) {
		t.Fatal("ToJavaScript() should not emit unescaped single-quoted refs")
	}
	if !strings.Contains(js, `$refs["button'\"];alert(1)//"]?.click()`) {
		t.Fatalf("ToJavaScript() should JSON-quote the ref name, got:\n%s", js)
	}
	if !strings.Contains(js, `e.key.toLowerCase() === "k'\"];alert(1)//"`) {
		t.Fatalf("ToJavaScript() should JSON-quote the key, got:\n%s", js)
	}
}

func TestShortcut_ToAlpineDirective(t *testing.T) {
	tests := []struct {
		name         string
		shortcut     *Shortcut
		wantContains []string
	}{
		{
			name: "Cmd+K",
			shortcut: &Shortcut{
				Primary: true,
				Key:     "K",
			},
			wantContains: []string{
				"primary: true",
				"meta: false",
				"ctrl: false",
				"alt: false",
				"shift: false",
				`key: "k"`,
			},
		},
		{
			name: "Ctrl+Shift+P",
			shortcut: &Shortcut{
				Ctrl:  true,
				Shift: true,
				Key:   "P",
			},
			wantContains: []string{
				"primary: false",
				"meta: false",
				"ctrl: true",
				"shift: true",
				`key: "p"`,
			},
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
			wantContains: []string{
				"primary: false",
				"meta: true",
				"ctrl: true",
				"alt: true",
				"shift: true",
				`key: "x"`,
			},
		},
		{
			name: "No modifiers",
			shortcut: &Shortcut{
				Key: "ESCAPE",
			},
			wantContains: []string{
				"primary: false",
				"meta: false",
				"ctrl: false",
				"alt: false",
				"shift: false",
				`key: "escape"`,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.shortcut.ToAlpineDirective()

			// Check that it's valid JS object syntax
			if !strings.HasPrefix(got, "{") || !strings.HasSuffix(got, "}") {
				t.Errorf("ToAlpineDirective() should return a JS object, got: %s", got)
			}

			for _, want := range tt.wantContains {
				if !strings.Contains(got, want) {
					t.Errorf("ToAlpineDirective() missing expected string %q\nGot: %s", want, got)
				}
			}
		})
	}
}

func TestShortcut_ToAlpineDirective_KeyLowercase(t *testing.T) {
	tests := []struct {
		input   string
		wantKey string
	}{
		{"Ctrl+K", "k"},
		{"Shift+DELETE", "delete"},
		{"Alt+F5", "f5"},
		{"Cmd+ArrowUp", "arrowup"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			s := NewShortcut(tt.input)
			directive := s.ToAlpineDirective()

			expectedKeyPart := `key: "` + tt.wantKey + `"`
			if !strings.Contains(directive, expectedKeyPart) {
				t.Errorf("ToAlpineDirective() key should be lowercase, want %q in: %s", expectedKeyPart, directive)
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

func BenchmarkNewShortcut_Simple(b *testing.B) {
	for i := 0; i < b.N; i++ {
		NewShortcut("K")
	}
}

func BenchmarkNewShortcut_Complex(b *testing.B) {
	for i := 0; i < b.N; i++ {
		NewShortcut("Ctrl+Alt+Shift+Meta+Delete")
	}
}

func BenchmarkToDisplayString(b *testing.B) {
	s := NewShortcut("Cmd+Shift+P")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.ToDisplayString(PlatformApple)
	}
}

func BenchmarkToJavaScript(b *testing.B) {
	s := NewShortcut("Ctrl+Alt+Delete")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.ToJavaScript("testRef")
	}
}

func BenchmarkToAlpineDirective(b *testing.B) {
	s := NewShortcut("Ctrl+Shift+K")
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		s.ToAlpineDirective()
	}
}
