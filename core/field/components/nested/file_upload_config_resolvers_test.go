package nested

import (
	"fmt"
	"strings"
	"testing"

	"github.com/goiridium/iridium/config"
	"github.com/goiridium/iridium/core/logger"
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
	previousLevel := logger.GetLevel()
	logger.SetLevel(config.LogLevelDebug)
	t.Cleanup(func() { logger.SetLevel(previousLevel) })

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
	previousLevel := logger.GetLevel()
	logger.SetLevel(config.LogLevelDebug)
	t.Cleanup(func() { logger.SetLevel(previousLevel) })

	warnIfMultipleUploadAllowsOneFile(true, 2)

	if len(recorded.warnings) != 0 {
		t.Fatalf("expected no warning, got %q", recorded.warnings)
	}
}

func TestMultipleUploadWithoutLimitDoesNotWarn(t *testing.T) {
	originalLogger := logger.Log
	recorded := &uploadWarningLogger{}
	logger.SetLogger(recorded)
	t.Cleanup(func() { logger.SetLogger(originalLogger) })
	previousLevel := logger.GetLevel()
	logger.SetLevel(config.LogLevelDebug)
	t.Cleanup(func() { logger.SetLevel(previousLevel) })

	warnIfMultipleUploadAllowsOneFile(true, 0)

	if len(recorded.warnings) != 0 {
		t.Fatalf("expected no warning for an unlimited upload, got %q", recorded.warnings)
	}
}

func TestFileUploadConfigDefaultsToUnlimitedFileCounts(t *testing.T) {
	config := NewFileUploadConfigResolvable[struct{}]()

	if config.MaxStorageFileCountInt.StaticValue != 0 {
		t.Fatalf("expected unlimited stored files by default, got %d", config.MaxStorageFileCountInt.StaticValue)
	}
	if config.MaxTempFileCountInt.StaticValue != 0 {
		t.Fatalf("expected unlimited temporary files by default, got %d", config.MaxTempFileCountInt.StaticValue)
	}
}
