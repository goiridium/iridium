package rules

import (
	"fmt"
	"testing"

	"github.com/iridiumgo/iridium/core/context/ctxRules"
)

type testFile struct {
	ext  string
	name string
	size int64
	mime string
}

func (f testFile) GetExtension() string { return f.ext }
func (f testFile) GetName() string      { return f.name }
func (f testFile) GetSize() int64       { return f.size }
func (f testFile) GetMimeType() string  { return f.mime }

func runRule(t *testing.T, rule *FileRule, files []FileRuleData) *ValidationError {
	t.Helper()

	if rule == nil || rule.ValidationCallback == nil {
		t.Fatalf("rule or ValidationCallback is nil")
	}

	var ctx ctxRules.ICtxRule
	return rule.ValidationCallback(ctx, files)
}

func assertRulePass(t *testing.T, err *ValidationError) {
	t.Helper()
	if err != nil {
		t.Fatalf("expected rule to pass, got %v", err)
	}
}

func assertRuleMessage(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil {
		t.Fatalf("expected rule to fail")
	}
	if got := err.Error(); got != want {
		t.Fatalf("expected message %q, got %q", want, got)
	}
}

func TestMaxFileSize(t *testing.T) {
	t.Run("ok_when_all_files_at_or_below_limit", func(t *testing.T) {
		rule := MaxFileSize(10)
		err := runRule(t, rule, []FileRuleData{
			testFile{size: 0},
			testFile{size: 10},
		})

		assertRulePass(t, err)
	})

	t.Run("fails_when_any_file_exceeds_limit", func(t *testing.T) {
		rule := MaxFileSize(10)
		err := runRule(t, rule, []FileRuleData{
			testFile{size: 10},
			testFile{size: 11},
		})

		assertRuleMessage(t, err, fmt.Sprintf("File size exceeds maximum allowed (%d bytes)", int64(10)))
	})
}

func TestMaxFileCount(t *testing.T) {
	t.Run("ok_when_at_limit", func(t *testing.T) {
		rule := MaxFileCount(2)
		err := runRule(t, rule, []FileRuleData{
			testFile{}, testFile{},
		})

		assertRulePass(t, err)
	})

	t.Run("fails_when_over_limit", func(t *testing.T) {
		rule := MaxFileCount(2)
		err := runRule(t, rule, []FileRuleData{
			testFile{}, testFile{}, testFile{},
		})

		assertRuleMessage(t, err, fmt.Sprintf("Maximum file count exceeded (%d)", 2))
	})
}

func TestMaxDirSizeBytes(t *testing.T) {
	t.Run("ok_when_sum_at_or_below_limit", func(t *testing.T) {
		rule := MaxDirSizeBytes(10)
		err := runRule(t, rule, []FileRuleData{
			testFile{size: 3},
			testFile{size: 7},
		})

		assertRulePass(t, err)
	})

	t.Run("fails_when_sum_exceeds_limit", func(t *testing.T) {
		rule := MaxDirSizeBytes(10)
		err := runRule(t, rule, []FileRuleData{
			testFile{size: 10},
			testFile{size: 1},
		})

		assertRuleMessage(t, err, fmt.Sprintf("Maximum directory size exceeded (%d bytes)", int64(10)))
	})
}

func TestAllowedExtensions(t *testing.T) {
	t.Run("ok_when_all_extensions_allowed", func(t *testing.T) {
		rule := AllowedExtensions([]string{".jpg", ".png"})
		err := runRule(t, rule, []FileRuleData{
			testFile{ext: ".jpg"},
			testFile{ext: ".png"},
		})

		assertRulePass(t, err)
	})

	t.Run("extension names normalized", func(t *testing.T) {
		rule := AllowedExtensions([]string{".jpg"})
		err := runRule(t, rule, []FileRuleData{
			testFile{ext: ".jpg"},
			testFile{ext: "JPEG"},
			testFile{ext: ".JPEG"},
			testFile{ext: "JPG"},
		})

		assertRulePass(t, err)
	})

	t.Run("fails_on_first_disallowed_extension", func(t *testing.T) {
		rule := AllowedExtensions([]string{".jpg"})
		err := runRule(t, rule, []FileRuleData{
			testFile{ext: ".jpg"},
			testFile{ext: ".exe"},
			testFile{ext: ".jpg"},
		})

		assertRuleMessage(t, err, fmt.Sprintf("File extension of %s not allowed", ".exe"))
	})
}

func TestBlockedExtensions(t *testing.T) {
	t.Run("ok_when_none_blocked", func(t *testing.T) {
		rule := BlockedExtensions([]string{".exe", ".bat"})
		err := runRule(t, rule, []FileRuleData{
			testFile{ext: ".jpg"},
			testFile{ext: ".png"},
		})

		assertRulePass(t, err)
	})

	t.Run("fails on common extension aliases", func(t *testing.T) {
		rule := AllowedExtensions([]string{".jpg", ".yml", ".html"})
		err := runRule(t, rule, []FileRuleData{
			testFile{ext: ".jpeg"},
			testFile{ext: ".yaml"},
			testFile{ext: ".htm"},
		})

		if err == nil {
			t.Fatalf("expected ok=false, got ok=true")
		}
		if err.Error() == "" {
			t.Fatalf("expected validation message, got nil")
		}
	})

	t.Run("fails_on_first_blocked_extension", func(t *testing.T) {
		rule := BlockedExtensions([]string{".exe", ".bat"})
		err := runRule(t, rule, []FileRuleData{
			testFile{ext: ".jpg"},
			testFile{ext: ".exe"},
		})

		assertRuleMessage(t, err, fmt.Sprintf("File extension of %s not allowed", ".exe"))
	})
}

func TestAllowedMimeTypes(t *testing.T) {
	t.Run("ok_when_all_mime_types_allowed", func(t *testing.T) {
		rule := AllowedMimeTypes([]string{"image/jpeg", "image/png"})
		err := runRule(t, rule, []FileRuleData{
			testFile{mime: "image/jpeg"},
			testFile{mime: "image/png"},
		})

		assertRulePass(t, err)
	})

	t.Run("fails_on_first_disallowed_mime_type", func(t *testing.T) {
		rule := AllowedMimeTypes([]string{"image/jpeg"})
		err := runRule(t, rule, []FileRuleData{
			testFile{mime: "image/jpeg"},
			testFile{mime: "application/octet-stream"},
		})

		assertRuleMessage(t, err, fmt.Sprintf("File mime type of %s not allowed", "application/octet-stream"))
	})
}

func TestMaxFileNameLength(t *testing.T) {
	t.Run("ok_when_all_file_names_within_limit", func(t *testing.T) {
		rule := MaxFileNameLength(5)
		err := runRule(t, rule, []FileRuleData{
			testFile{name: "a.txt"},
			testFile{name: "hello"},
		})

		assertRulePass(t, err)
	})

	t.Run("fails_when_any_file_name_exceeds_limit", func(t *testing.T) {
		rule := MaxFileNameLength(5)
		err := runRule(t, rule, []FileRuleData{
			testFile{name: "toolongname.txt"},
		})

		assertRuleMessage(t, err, fmt.Sprintf("File name exceeds maximum allowed length (%d characters)", 5))
	})
}
