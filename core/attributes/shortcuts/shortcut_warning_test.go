package shortcuts

import (
	"fmt"
	"strings"
	"sync"
	"testing"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/logger"
)

// warningRecorder collects the warnings logged while it is installed.
type warningRecorder struct {
	mu       sync.Mutex
	warnings []string
}

func (r *warningRecorder) Debug(string, ...any) {}
func (r *warningRecorder) Info(string, ...any)  {}
func (r *warningRecorder) Error(string, ...any) {}
func (r *warningRecorder) Warn(msg string, args ...any) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.warnings = append(r.warnings, fmt.Sprintf(msg, args...))
}

func (r *warningRecorder) mentioning(part string) int {
	r.mu.Lock()
	defer r.mu.Unlock()
	count := 0
	for _, warning := range r.warnings {
		if strings.Contains(warning, part) {
			count++
		}
	}
	return count
}

// NewShortcut dropped a modifier it didn't know without a word: "Crtl+J"
// became a plain J, which fires on every j typed outside a field, and a
// shortcut with no key never matched. Both are still built as before, but
// logged, once per shortcut however often it is built (ShortcutFn builds it
// on every request).
func TestNewShortcutWarnsOnceAboutWhatItCannotUse(t *testing.T) {
	recorder := &warningRecorder{}
	previous := logger.Log
	logger.SetLogger(recorder)
	t.Cleanup(func() { logger.SetLogger(previous) })
	previousLevel := logger.GetLevel()
	logger.SetLevel(config.LogLevelDebug)
	t.Cleanup(func() { logger.SetLevel(previousLevel) })

	var wg sync.WaitGroup
	for range 8 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if s := NewShortcut("Crtl+Shift+J"); s.Ctrl || !s.Shift || s.Key != "J" {
				t.Errorf("Crtl+Shift+J = %+v, want Shift+J", s)
			}
			NewShortcut("Alt+Shift+")
			NewShortcut("Ctrl+Shift+J")
			NewShortcut("Ctrl++")
			NewShortcut("")
		}()
	}
	wg.Wait()

	if got := recorder.mentioning(`"crtl"`); got != 1 {
		t.Errorf("the unknown modifier was warned about %d times, want once: %q", got, recorder.warnings)
	}
	if got := recorder.mentioning(`"Alt+Shift+"`); got != 1 {
		t.Errorf("the shortcut without a key was warned about %d times, want once: %q", got, recorder.warnings)
	}
	if len(recorder.warnings) != 2 {
		t.Errorf("warnings %q, want only those two", recorder.warnings)
	}
}
