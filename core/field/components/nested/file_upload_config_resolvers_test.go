package nested

import (
	"fmt"
	"strings"
	"testing"

	"github.com/iridiumgo/iridium/core/logger"
)

type uploadWarningLogger struct {
	warnings []string
}

func (l *uploadWarningLogger) Debug(string, ...any) {}
func (l *uploadWarningLogger) Info(string, ...any)  {}
func (l *uploadWarningLogger) Error(string, ...any) {}
func (l *uploadWarningLogger) Warn(message string, args ...any) {
	l.warnings = append(l.warnings, fmt.Sprintf(message, args...))
}

func TestWarnIfMultipleUploadAllowsOneFile(t *testing.T) {
	originalLogger := logger.Log
	recorded := &uploadWarningLogger{}
	logger.SetLogger(recorded)
	t.Cleanup(func() { logger.SetLogger(originalLogger) })

	warnIfMultipleUploadAllowsOneFile(true, 1)

	if len(recorded.warnings) != 1 {
		t.Fatalf("expected one warning, got %d", len(recorded.warnings))
	}
	if !strings.Contains(recorded.warnings[0], "StorageMaxFileCount") {
		t.Fatalf("expected warning to identify StorageMaxFileCount, got %q", recorded.warnings[0])
	}
}

func TestMultipleUploadWithLargerLimitDoesNotWarn(t *testing.T) {
	originalLogger := logger.Log
	recorded := &uploadWarningLogger{}
	logger.SetLogger(recorded)
	t.Cleanup(func() { logger.SetLogger(originalLogger) })

	warnIfMultipleUploadAllowsOneFile(true, 2)

	if len(recorded.warnings) != 0 {
		t.Fatalf("expected no warning, got %q", recorded.warnings)
	}
}
